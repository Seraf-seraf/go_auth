package auth

import (
	"context"
	"github.com/sirupsen/logrus"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/validator"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strconv"
)

type Service struct {
	a.AuthServer
	userRepo repositories.UserRepository
	tokenSrv *token.Service
	log      logrus.FieldLogger
}

func NewAuthService(
	tokenSrv *token.Service,
	userRepo repositories.UserRepository,
	log logrus.FieldLogger,
) a.AuthServer {
	return &Service{
		userRepo: userRepo,
		tokenSrv: tokenSrv,
		log:      log,
	}
}

func (s *Service) Register(ctx context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	log := s.log

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if user != nil {
		return nil, models.ErrEmailAlreadyExists
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, "ошибка хеширования пароля")
	}

	user = &models.User{
		Email:    req.Email,
		Password: string(password),
	}

	if user, err = s.userRepo.CreateUser(user); err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, "ошибка при сохранении пользователя")
	}

	refreshToken, err := s.tokenSrv.CreateRefreshToken(user)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, "ошибка при создании refresh токена")
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) Login(ctx context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	log := s.log

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	if user == nil {
		return nil, models.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, models.ErrInvalidCredentials
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}
	refreshToken, err := s.tokenSrv.CreateRefreshToken(user)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) Logout(ctx context.Context, req *a.LogoutRequest) (*a.LogoutResponse, error) {
	log := s.log
	authToken, ok := ctx.Value("token").(string)
	if !ok {
		log.Error(token.ErrInvalidToken.Error())
		return nil, token.ErrInvalidToken
	}

	parsedToken, err := s.tokenSrv.ParseToken(authToken)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	if !parsedToken.Valid {
		return nil, token.ErrInvalidToken
	}

	userID, err := parsedToken.Claims.GetSubject()
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	parsedID, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	user, err := s.userRepo.FindById(uint(parsedID))
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	if user == nil {
		return nil, models.ErrUserNotFound
	}

	err = s.tokenSrv.DeleteUserTokens(user)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	err = s.tokenSrv.AddTokenToBlacklist(parsedToken)
	if err != nil {
		log.Error(err.Error())
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshAccessToken(context.Context, *a.RefreshAccessTokenRequest) (*a.TokenResponse, error) {
	return &a.TokenResponse{
		AccessToken:  "321321",
		RefreshToken: "312321312",
	}, nil
}

func (s *Service) GetPublicKey(context.Context, *a.GetPublicKeyRequest) (*a.GetPublicKeyResponse, error) {
	jwk, err := s.tokenSrv.GenerateJWK()
	if err != nil {
		s.log.Error(err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.GetPublicKeyResponse{
		Kty:       jwk.Kty,
		N:         jwk.N,
		E:         jwk.E,
		Alg:       jwk.Alg,
		Kid:       jwk.Kid,
		PublicKey: jwk.PublicKey,
	}, nil
}

func (s *Service) GetResetPasswordToken(context.Context, *a.GenerateResetPasswordTokenRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}

func (s *Service) ResetPassword(context.Context, *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}
