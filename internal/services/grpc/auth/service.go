package auth

import (
	"context"
	"errors"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/user"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	a.AuthServer
	userRepo           interfaces.UserRepository
	tokenSrv           *token.Service
	dbClient           *database.Client
	passwordHistorySvc *passwordhistory.Service
}

func NewAuthService(
	tokenSrv *token.Service,
	userRepo interfaces.UserRepository,
	client *database.Client,
	passwordHistorySvc *passwordhistory.Service,
) a.AuthServer {
	return &Service{
		userRepo:           userRepo,
		tokenSrv:           tokenSrv,
		dbClient:           client,
		passwordHistorySvc: passwordHistorySvc,
	}
}

func (s *Service) Register(ctx context.Context, req *a.RegisterRequest) (*a.RegisterResponse, error) {
	const appCtx = "services.auth.Service.Register"
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if req.Password != req.PasswordConfirmation {
		return nil, status.Error(codes.InvalidArgument, "пароли не совпадают")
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
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	createdUser, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		zap.L().Error(appCtx+": save user failed", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, createdUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to persist password history")
	}

	return &a.RegisterResponse{
		Message: "Регистрация успешна, активируйте аккаунт",
		Data: &u.UserDTO{
			Id:        uint64(createdUser.ID),
			Email:     createdUser.Email,
			CreatedAt: timestamppb.New(createdUser.CreatedAt),
			UpdatedAt: timestamppb.New(createdUser.UpdatedAt),
		},
	}, nil
}

func (s *Service) Login(ctx context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, models.ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, models.ErrUserIsNotActivated
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	var latestPassword *models.PasswordHistory
	if user.PasswordChangeDueAt == nil {
		latestPassword, err = s.passwordHistorySvc.GetLatestPassword(ctx, user)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	if due := user.PasswordChangeDueTime(latestPassword); due != nil && due.Before(time.Now()) {
		return nil, models.ErrPasswordExpired
	}

	return s.generateTokenResponse(ctx, user)
}

func (s *Service) Logout(ctx context.Context, req *a.LogoutRequest) (*a.LogoutResponse, error) {
	const appCtx = "services.auth.Service.Logout"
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
		zap.L().Error(appCtx+": delete refresh token failed", zap.Error(err))
		return nil, status.Errorf(codes.Internal, "error deleting refresh token: %v", err)
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshTokens(ctx context.Context, req *a.RefreshTokensRequest) (*a.TokenResponse, error) {
	const appCtx = "services.auth.Service.RefreshTokens"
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

	var latestPassword *models.PasswordHistory
	if user.PasswordChangeDueAt == nil {
		latestPassword, err = s.passwordHistorySvc.GetLatestPassword(ctx, user)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	if due := user.PasswordChangeDueTime(latestPassword); due != nil && due.Before(time.Now()) {
		return nil, models.ErrPasswordExpired
	}

	err = s.tokenSrv.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		zap.L().Error(appCtx+": delete refresh token failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "ошибка при удалении refresh токена")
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

// Helper functions
func (s *Service) generateTokenResponse(ctx context.Context, user *models.User) (*a.TokenResponse, error) {
	accessToken, refreshToken, err := s.generateTokens(ctx, user)
	if err != nil {
		return nil, err
	}

	if accessToken == nil || refreshToken == nil {
		return nil, status.Error(codes.Internal, "пустые токены")
	}

	return &a.TokenResponse{
		AccessToken:  accessToken.Jwt.Raw,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) generateTokens(ctx context.Context, user *models.User) (*models.AccessToken, *models.RefreshToken, error) {
	const appCtx = "services.auth.Service.generateTokens"
	var refreshToken *models.RefreshToken
	var accessToken *models.AccessToken
	var refreshErr, accessErr error

	refreshToken, refreshErr = s.tokenSrv.NewRefreshToken(ctx, user)
	accessToken, accessErr = s.tokenSrv.NewAccessToken(user)

	if refreshErr != nil {
		zap.L().Error(appCtx+": refresh token", zap.Error(refreshErr))
		return nil, nil, status.Errorf(codes.Internal, "error create refreshToken: %v", refreshErr)
	}
	if accessErr != nil {
		zap.L().Error(appCtx+": access token", zap.Error(accessErr))
		return nil, nil, status.Errorf(codes.Internal, "error create accessToken: %v", refreshErr)
	}

	return accessToken, refreshToken, nil
}
