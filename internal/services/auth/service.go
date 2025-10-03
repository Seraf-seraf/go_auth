package auth

import (
	"context"
	"errors"
	"fmt"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	m "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/mailer"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/template"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"log"
	"net/http"
	"net/url"
)

type Service struct {
	a.AuthServer
	userRepo interfaces.UserRepository
	tokenSrv *token.Service
	dbClient *database.Client
	mailer   m.MailSender
}

func NewAuthService(
	tokenSrv *token.Service,
	userRepo interfaces.UserRepository,
	client *database.Client,
	mailer m.MailSender,
) a.AuthServer {
	return &Service{
		userRepo: userRepo,
		tokenSrv: tokenSrv,
		dbClient: client,
		mailer:   mailer,
	}
}

func (s *Service) Register(ctx context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if existingUser != nil {
		return nil, models.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Register: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	createdUser, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		log.Printf("Register: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.generateTokenResponse(ctx, createdUser)
}

func (s *Service) Login(ctx context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, models.ErrInvalidCredentials
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	return s.generateTokenResponse(ctx, user)
}

func (s *Service) Logout(ctx context.Context, req *a.LogoutRequest) (*a.LogoutResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	stringRefreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	refreshToken, err := s.tokenSrv.FindRefreshToken(ctx, stringRefreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	err = s.tokenSrv.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		log.Printf("Logout: %v", err)
		return nil, status.Errorf(codes.Internal, "error deleting refresh token: %v", err)
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshTokens(ctx context.Context, req *a.RefreshTokensRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	stringRefreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	refreshToken, err := s.tokenSrv.FindRefreshToken(ctx, stringRefreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	user, err := s.userRepo.FindById(ctx, refreshToken.UserID)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	err = s.tokenSrv.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		log.Printf("RefreshTokens: %v", err)
		return nil, status.Error(codes.Internal, "Ошибка при удалении refresh токена")
	}

	return s.generateTokenResponse(ctx, user)
}

func (s *Service) GetJwkSet(ctx context.Context, _ *a.GetJwkSetRequest) (*a.GetJwkSetResponse, error) {
	jwkSet, err := s.tokenSrv.GetJwkSet(ctx)
	if err != nil {
		return nil, err
	}

	return &a.GetJwkSetResponse{Keys: jwkSet}, nil
}

func (s *Service) GenerateResetPasswordToken(
	ctx context.Context,
	req *a.GenerateResetPasswordTokenRequest,
) (*a.ResetPasswordResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	recoveryPasswordToken, err := s.tokenSrv.NewResetPasswordToken(ctx, user)
	if err != nil {
		log.Printf("GenerateResetPasswordToken: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	cfg := config.MustLoad().HttpServer
	baseUrl := fmt.Sprintf("%s/api/v1/reset_password", fmt.Sprintf("%s:%s", cfg.Host, cfg.Port))
	params := url.Values{}
	params.Add("token", recoveryPasswordToken.Token)
	fullURL := fmt.Sprintf("%s?%s", baseUrl, params.Encode())

	go func() {
		if err = s.mailer.SendRecoveryPasswordEmail(ctx, req.Email, fullURL); err != nil {
			log.Println(err)
		}
	}()

	return &a.ResetPasswordResponse{
		Message: "Ссылка для восстановления пароля отправлена на почту",
	}, nil
}

func ResetPasswordPage(w http.ResponseWriter, r *http.Request, _ map[string]string) {
	t := r.URL.Query().Get("token")

	html, err := template.RenderHTMLTemplate("web/templates/reset_password_form.html", map[string]string{
		"ResetPasswordToken": t,
	})
	if err != nil {
		log.Printf("ResetPasswordPage: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func (s *Service) ResetPassword(ctx context.Context, req *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, models.ErrUnauthenticated
	}

	user, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("ResetPassword: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	err = s.dbClient.DB.Transaction(func(tx *gorm.DB) error {
		userRepo := s.userRepo.WithTx(tx)

		user.Password = string(hashedPassword)
		user, err = userRepo.UpdateUser(ctx, user)
		if err != nil {
			log.Printf("ResetPassword: %v", err)
			return err
		}

		resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(tx)
		if err != nil {
			log.Printf("ResetPassword: %v", err)
			return err
		}

		return resetPasswordTokenRepo.DeleteUserTokens(ctx, user)
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.ResetPasswordResponse{
		Message: "Пароль был обновлен",
	}, nil
}

// Helper functions
func (s *Service) generateTokenResponse(ctx context.Context, user *models.User) (*a.TokenResponse, error) {
	accessToken, refreshToken, err := s.generateTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	return &a.TokenResponse{
		AccessToken:  accessToken.Jwt.Raw,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) generateTokens(ctx context.Context, user *models.User) (*models.AccessToken, *models.RefreshToken, error) {
	var refreshToken *models.RefreshToken
	var accessToken *models.AccessToken
	var refreshErr, accessErr error

	refreshToken, refreshErr = s.tokenSrv.NewRefreshToken(ctx, user)
	accessToken, accessErr = s.tokenSrv.NewAccessToken(user)

	if refreshErr != nil {
		log.Printf("generateTokens: %v", refreshErr)
		return nil, nil, status.Errorf(codes.Internal, "error create refreshToken: %v", refreshErr)
	}
	if accessErr != nil {
		log.Printf("generateTokens: %v", refreshErr)
		return nil, nil, status.Errorf(codes.Internal, "error create accessToken: %v", refreshErr)
	}

	return accessToken, refreshToken, nil
}
