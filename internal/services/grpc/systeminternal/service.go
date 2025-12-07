package systeminternal

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/passwordhistory"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	si "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/system_internal"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/user"
	"google.golang.org/protobuf/types/known/durationpb"
)

const issueTokensScope = "tokens.issue"

type Service struct {
	si.UnimplementedSystemInternalServer
	cfg                *config.Config
	clients            interfaces.SystemClientRepository
	users              interfaces.UserRepository
	tokenSrv           *token.Service
	passwordHistorySvc *passwordhistory.Service
}

func NewService(
	cfg *config.Config,
	clients interfaces.SystemClientRepository,
	users interfaces.UserRepository,
	tokenSrv *token.Service,
	passwordHistorySvc *passwordhistory.Service,
) (*Service, error) {
	if cfg == nil {
		return nil, config.ErrConfigIsNil
	}
	if clients == nil {
		return nil, pkgerrors.NewInternalError("system client repository is nil")
	}
	if users == nil {
		return nil, pkgerrors.NewInternalError("user repository is nil")
	}
	if tokenSrv == nil {
		return nil, token.ErrTokenServiceIsNil
	}
	if passwordHistorySvc == nil {
		return nil, pkgerrors.NewInternalError("password history service is nil")
	}

	return &Service{
		cfg:                cfg,
		clients:            clients,
		users:              users,
		tokenSrv:           tokenSrv,
		passwordHistorySvc: passwordHistorySvc,
	}, nil
}

func (s *Service) IssueClientToken(ctx context.Context, req *si.IssueClientTokenRequest) (*si.IssueClientTokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	client, err := s.clients.FindByClientID(ctx, req.ClientId)
	if err != nil {
		return nil, err
	}
	if !client.IsActive {
		return nil, models.ErrSystemClientInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(client.ClientSecretHash), []byte(req.ClientSecret)); err != nil {
		return nil, models.ErrInvalidClientSecret
	}

	tokenValue, ttl, err := s.tokenSrv.NewClientAccessToken(client)
	if err != nil {
		zap.L().Error("systeminternal.IssueClientToken: issue token failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("failed to issue client token")
	}

	if err := s.clients.UpdateLastUsedAt(ctx, client.ID, time.Now().UTC()); err != nil {
		zap.L().Warn("systeminternal.IssueClientToken: update last used failed", zap.Error(err))
	}

	return &si.IssueClientTokenResponse{
		AccessToken: tokenValue,
		ExpiresIn:   durationpb.New(ttl),
	}, nil
}

func (s *Service) IssueTokens(ctx context.Context, req *si.IssueSystemTokensRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	rawToken, err := extractBearerToken(ctx)
	if err != nil {
		return nil, err
	}

	clientToken, err := s.tokenSrv.ValidateClientToken(ctx, rawToken)
	if err != nil {
		return nil, err
	}

	if clientToken == nil {
		return nil, pkgerrors.NewInternalError("invalid client token")
	}

	client, err := s.clients.FindByClientID(ctx, clientToken.ClientID)
	if err != nil {
		return nil, err
	}

	if !client.IsActive {
		return nil, models.ErrSystemClientInactive
	}

	if !clientToken.HasScope(issueTokensScope) {
		return nil, models.ErrMissingClientScope
	}

	user, err := s.users.FindById(ctx, uint(req.UserId))
	if err != nil {
		return nil, err
	}

	refreshToken, refreshErr := s.tokenSrv.NewRefreshToken(ctx, user)
	if refreshErr != nil {
		zap.L().Error("systeminternal.IssueTokens: refresh token", zap.Error(refreshErr))
		return nil, pkgerrors.NewInternalError("failed to create refresh token")
	}

	accessToken, accessErr := s.tokenSrv.NewAccessToken(user)
	if accessErr != nil {
		zap.L().Error("systeminternal.IssueTokens: access token", zap.Error(accessErr))
		return nil, pkgerrors.NewInternalError("failed to create access token")
	}

	return &a.TokenResponse{
		AccessToken:  accessToken.Jwt.Raw,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) RegisterAdmin(ctx context.Context, req *a.RegisterRequest) (*a.RegisterResponse, error) {
	const appCtx = "services.systeminternal.Service.RegisterAdmin"
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	rawToken, err := extractBearerToken(ctx)
	if err != nil {
		return nil, err
	}

	clientToken, err := s.tokenSrv.ValidateClientToken(ctx, rawToken)
	if err != nil {
		return nil, err
	}

	if clientToken == nil {
		return nil, pkgerrors.NewInternalError("invalid client token")
	}

	client, err := s.clients.FindByClientID(ctx, clientToken.ClientID)
	if err != nil {
		return nil, err
	}

	if !client.IsActive {
		return nil, models.ErrSystemClientInactive
	}

	if req.Password != req.PasswordConfirmation {
		return nil, pkgerrors.NewChangePasswordError(codes.InvalidArgument, "пароли не совпадают")
	}

	existingUser, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	if existingUser != nil {
		return nil, models.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error())
	}

	now := time.Now()
	user := &models.User{
		Email:                  req.Email,
		Password:               string(hashedPassword),
		IsActive:               true,
		CanForceUpdatePassword: true,
	}
	user.UpdatePasswordSchedule(now, s.cfg.Auth.MinPasswordAge, s.cfg.Auth.MaxPasswordAge)

	createdUser, err := s.users.CreateUser(ctx, user)
	if err != nil {
		zap.L().Error(appCtx+": save user failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error())
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, createdUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("failed to persist password history")
	}

	return &a.RegisterResponse{
		Message: "Администратор создан",
		Data: &u.UserDTO{
			Id:                        uint64(createdUser.ID),
			Email:                     createdUser.Email,
			CreatedAt:                 timestamppb.New(createdUser.CreatedAt),
			UpdatedAt:                 timestamppb.New(createdUser.UpdatedAt),
			PasswordChangeDueAt:       timestamppb.New(*createdUser.PasswordChangeDueAt),
			PasswordChangeAvailableAt: timestamppb.New(*createdUser.PasswordChangeAvailableAt),
			PasswordLastChangedAt:     timestamppb.New(*createdUser.PasswordLastChangedAt),
		},
	}, nil
}

func extractBearerToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", models.ErrMissingClientToken
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return "", models.ErrMissingClientToken
	}

	value := strings.TrimSpace(values[0])
	if value == "" {
		return "", models.ErrMissingClientToken
	}

	if len(value) > 7 && strings.EqualFold(value[:6], "bearer") {
		t := strings.TrimSpace(value[6:])
		if t == "" {
			return "", models.ErrMissingClientToken
		}
		return t, nil
	}

	return "", models.ErrMissingClientToken
}
