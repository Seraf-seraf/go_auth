package systeminternal

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/durationpb"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/auth"
	si "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/system_internal"
)

type Service struct {
	si.UnimplementedSystemInternalServer
	clients  interfaces.SystemClientRepository
	users    interfaces.UserRepository
	tokenSrv *token.Service
}

func NewService(
	clients interfaces.SystemClientRepository,
	users interfaces.UserRepository,
	tokenSrv *token.Service,
) (*Service, error) {
	if clients == nil {
		return nil, pkgerrors.NewInternalError("system client repository is nil")
	}
	if users == nil {
		return nil, pkgerrors.NewInternalError("user repository is nil")
	}
	if tokenSrv == nil {
		return nil, token.ErrTokenServiceIsNil
	}

	return &Service{
		clients:  clients,
		users:    users,
		tokenSrv: tokenSrv,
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

	rawToken, err := utils.ExtractBearerToken(ctx)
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

func (s *Service) GrantAdmin(ctx context.Context, req *si.UpdateAdminRoleRequest) (*si.UpdateAdminRoleResponse, error) {
	return s.updateAdminRole(ctx, req, true)
}

func (s *Service) RevokeAdmin(ctx context.Context, req *si.UpdateAdminRoleRequest) (*si.UpdateAdminRoleResponse, error) {
	return s.updateAdminRole(ctx, req, false)
}

func (s *Service) RevokeAllSessions(ctx context.Context, req *si.RevokeAllSessionsByUserIdRequest) (*si.RevokeAllSessionsByUserIdResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	rawToken, err := utils.ExtractBearerToken(ctx)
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

	user, err := s.users.FindById(ctx, uint(req.Id))
	if err != nil {
		return nil, err
	}

	if err := s.tokenSrv.DeleteUserTokens(ctx, user); err != nil {
		return nil, pkgerrors.NewInternalError("failed to revoke user sessions")
	}

	return &si.RevokeAllSessionsByUserIdResponse{
		Message: "Сессии пользователя завершены",
		Status:  "ok",
	}, nil
}

func (s *Service) updateAdminRole(ctx context.Context, req *si.UpdateAdminRoleRequest, isAdmin bool) (*si.UpdateAdminRoleResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error())
	}

	rawToken, err := utils.ExtractBearerToken(ctx)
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

	user, err := s.users.FindById(ctx, uint(req.UserId))
	if err != nil {
		return nil, err
	}

	user.CanForceUpdatePassword = isAdmin

	if _, err := s.users.UpdateUser(ctx, user); err != nil {
		return nil, pkgerrors.NewInternalError("failed to update user admin role")
	}

	message := "Роль администратора снята"
	if isAdmin {
		message = "Роль администратора назначена"
	}

	return &si.UpdateAdminRoleResponse{
		Message: message,
		Status:  "ok",
	}, nil
}
