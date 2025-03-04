package auth_service

import (
	"context"
	c "gitlab.event-horizon.systems/serafim/gen-go/contracts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthService struct {
	c.AuthServer
}

func (s *AuthService) Ping(context.Context, *c.PingRequest) (*c.PingResponse, error) {
	return &c.PingResponse{Message: "pong"}, nil
}

func (s *AuthService) Register(context.Context, *c.RegisterRequest) (*c.TokenResponse, error) {
	return nil, status.Error(codes.InvalidArgument, "неверный формат почты")
}

func (s *AuthService) Login(context.Context, *c.LoginRequest) (*c.TokenResponse, error) {
	return &c.TokenResponse{
		AccessToken:  "321321",
		RefreshToken: "312321312",
	}, nil
}

func (s *AuthService) RefreshAccessToken(context.Context, *c.RefreshAccessTokenRequest) (*c.TokenResponse, error) {
	return &c.TokenResponse{
		AccessToken:  "321321",
		RefreshToken: "312321312",
	}, nil
}
