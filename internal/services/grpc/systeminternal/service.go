package systeminternal

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token"
	a "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/auth"
	si "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/system_internal"
	"google.golang.org/protobuf/types/known/durationpb"
)

const issueTokensScope = "tokens.issue"

type Service struct {
	si.UnimplementedSystemInternalServer
	cfg      *config.Config
	clients  interfaces.SystemClientRepository
	users    interfaces.UserRepository
	tokenSrv *token.Service
}

func NewService(
	cfg *config.Config,
	clients interfaces.SystemClientRepository,
	users interfaces.UserRepository,
	tokenSrv *token.Service,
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

	return &Service{
		cfg:      cfg,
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
