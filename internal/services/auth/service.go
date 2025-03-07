package auth

import (
	"context"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	a.AuthServer
}

func (s *Service) Register(context.Context, *a.RegisterRequest) (*a.TokenResponse, error) {
	return nil, status.Error(codes.InvalidArgument, "неверный формат почты")
}

func (s *Service) Login(context.Context, *a.LoginRequest) (*a.TokenResponse, error) {
	return &a.TokenResponse{
		AccessToken:  "321321",
		RefreshToken: "312321312",
	}, nil
}

func (s *Service) Logout(context.Context, *a.LogoutRequest) (*a.LogoutResponse, error) {
	return &a.LogoutResponse{}, nil
}

func (s *Service) RefreshAccessToken(context.Context, *a.RefreshAccessTokenRequest) (*a.TokenResponse, error) {
	return &a.TokenResponse{
		AccessToken:  "321321",
		RefreshToken: "312321312",
	}, nil
}

func (s *Service) GetPublicKey(context.Context, *a.GetPublicKeyRequest) (*a.GetPublicKeyResponse, error) {
	return &a.GetPublicKeyResponse{}, nil
}

func (s *Service) GetResetPasswordToken(context.Context, *a.GenerateResetPasswordTokenRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}

func (s *Service) ResetPassword(context.Context, *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}
