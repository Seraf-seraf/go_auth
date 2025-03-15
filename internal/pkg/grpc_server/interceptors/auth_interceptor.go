package interceptors

import (
	"context"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	token2 "gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"log"
	"strings"
)

var closedMethods = map[string]bool{
	"/SingleSignOn.Auth/Logout":             true,
	"/SingleSignOn.Auth/RefreshAccessToken": true,
	"/SingleSignOn.Auth/ResetPassword":      true,
}

func AuthInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	log.Println(info.FullMethod)

	_, exist := closedMethods[info.FullMethod]
	if !exist {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata отсутствует")
	}

	authHeaders, exist := md["authorization"]
	if !exist || len(authHeaders) == 0 {
		return nil, token2.ErrInvalidToken
	}

	token := authHeaders[0]

	const prefix = "Bearer "
	if strings.HasPrefix(token, prefix) {
		token = strings.TrimPrefix(token, prefix)
		ctx = context.WithValue(ctx, "token", token)
	} else {
		return nil, token2.ErrInvalidToken
	}

	blackListTokenRepo, ok := ctx.Value("blackListTokenRepo").(repositories.BlackListTokenRepository)
	if !ok {
		return nil, status.Error(codes.Internal, "не найден BlackListTokenRepository")
	}

	blocked, err := blackListTokenRepo.IsBlocked(token)
	if err != nil {
		return nil, err
	}

	if blocked {
		return nil, token2.ErrInvalidToken
	}

	return handler(ctx, req)
}
