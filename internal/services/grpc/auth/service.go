package auth

import (
	"context"
	"errors"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/database"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/user"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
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
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	if req.Password != req.PasswordConfirmation {
		return nil, pkgerrors.NewChangePasswordError(codes.InvalidArgument, "пароли не совпадают").GRPCError()
	}

	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	if existingUser != nil {
		return nil, models.ErrEmailAlreadyExists.GRPCError()
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	createdUser, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		zap.L().Error(appCtx+": save user failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, createdUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("failed to persist password history").GRPCError()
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
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, models.ErrInvalidCredentials.GRPCError()
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials.GRPCError()
	}

	if !user.IsActive {
		return nil, models.ErrUserIsNotActivated.GRPCError()
	}

	var latestPassword *models.PasswordHistory
	if user.PasswordChangeDueAt == nil {
		latestPassword, err = s.passwordHistorySvc.GetLatestPassword(ctx, user)
		if err != nil {
			return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
		}
	}

	if due := user.PasswordChangeDueTime(latestPassword); due != nil && due.Before(time.Now()) {
		return nil, models.ErrPasswordExpired.GRPCError()
	}

	return s.generateTokenResponse(ctx, user)
}

func (s *Service) Logout(ctx context.Context, req *a.LogoutRequest) (*a.LogoutResponse, error) {
	const appCtx = "services.auth.Service.Logout"
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	stringRefreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated.GRPCError()
	}

	refreshToken, err := s.tokenSrv.FindRefreshToken(ctx, stringRefreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated.GRPCError()
	}

	err = s.tokenSrv.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		zap.L().Error(appCtx+": delete refresh token failed", zap.Error(err))
		return nil, pkgerrors.NewInternalErrorf("error deleting refresh token: %v", err).GRPCError()
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshTokens(ctx context.Context, req *a.RefreshTokensRequest) (*a.TokenResponse, error) {
	const appCtx = "services.auth.Service.RefreshTokens"
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	stringRefreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated.GRPCError()
	}

	refreshToken, err := s.tokenSrv.FindRefreshToken(ctx, stringRefreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated.GRPCError()
	}

	user, err := s.userRepo.FindById(ctx, refreshToken.UserID)
	if err != nil {
		return nil, models.ErrUnauthenticated.GRPCError()
	}

	var latestPassword *models.PasswordHistory
	if user.PasswordChangeDueAt == nil {
		latestPassword, err = s.passwordHistorySvc.GetLatestPassword(ctx, user)
		if err != nil {
			return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
		}
	}

	if due := user.PasswordChangeDueTime(latestPassword); due != nil && due.Before(time.Now()) {
		return nil, models.ErrPasswordExpired.GRPCError()
	}

	err = s.tokenSrv.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		zap.L().Error(appCtx+": delete refresh token failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("ошибка при удалении refresh токена").GRPCError()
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
		return nil, pkgerrors.NewInternalError("пустые токены").GRPCError()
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
		return nil, nil, pkgerrors.NewInternalErrorf("error create refreshToken: %v", refreshErr).GRPCError()
	}
	if accessErr != nil {
		zap.L().Error(appCtx+": access token", zap.Error(accessErr))
		return nil, nil, pkgerrors.NewInternalErrorf("error create accessToken: %v", refreshErr).GRPCError()
	}

	return accessToken, refreshToken, nil
}
