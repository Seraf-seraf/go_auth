package auth

import (
	"context"
	"errors"
	"fmt"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	a "gitlab.event-horizon.systems/serafim/sso_grpc_definitions/gen/auth"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sync"
)

type Service struct {
	a.AuthServer
	userRepo interfaces.UserRepository
	tokenSrv *token.Service
}

func NewService(
	tokenSrv *token.Service,
	userRepo interfaces.UserRepository,
) a.AuthServer {
	return &Service{
		userRepo: userRepo,
		tokenSrv: tokenSrv,
	}
}

func (s *Service) Register(_ context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		return nil, fmt.Errorf("error during find user by email: %w", err)
	}

	if existingUser != nil {
		return nil, models.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error hashing password: %w", err)
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	createdUser, err := s.userRepo.CreateUser(user)
	if err != nil {
		return nil, models.ErrUserNotFound
	}

	return s.generateTokenResponse(createdUser)
}

func (s *Service) Login(_ context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, models.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	return s.generateTokenResponse(user)
}

func (s *Service) Logout(ctx context.Context, req *a.LogoutRequest) (*a.LogoutResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	stringRefreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	refreshToken, err := s.tokenSrv.GetValidRefreshToken(stringRefreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	err = s.tokenSrv.DeleteRefreshToken(refreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "error deleting refresh token: %v", err)
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshTokens(ctx context.Context, req *a.RefreshTokensRequest) (*a.TokenResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	refreshToken, err := s.tokenSrv.ExtractTokenFromContext(ctx)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	validRefreshToken, err := s.tokenSrv.GetValidRefreshToken(refreshToken)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	user, err := s.userRepo.FindById(validRefreshToken.UserID)
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	newAccessToken, newRefreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	err = s.tokenSrv.DeleteRefreshToken(validRefreshToken)
	if err != nil {
		return nil, status.Error(codes.Internal, "Ошибка при удалении refresh токена")
	}

	return &a.TokenResponse{
		AccessToken:  newAccessToken.Token,
		RefreshToken: newRefreshToken.Token,
	}, nil
}

func (s *Service) GetJWK(_ context.Context, req *a.GetJWKRequest) (*a.GetJWKResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	jwk, err := s.tokenSrv.GenerateJWK()
	if err != nil {
		return nil, err
	}

	return &a.GetJWKResponse{
		Kty:       jwk.Kty,
		N:         jwk.N,
		E:         jwk.E,
		Alg:       jwk.Alg,
		Kid:       jwk.Kid,
		PublicKey: jwk.PublicKey,
	}, nil
}

func (s *Service) GenerateResetPasswordToken(_ context.Context, req *a.GenerateResetPasswordTokenRequest) (*a.ResetPasswordResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &a.ResetPasswordResponse{
		Message: "unimplemented handler",
	}, nil
}

func (s *Service) ResetPassword(_ context.Context, req *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &a.ResetPasswordResponse{
		Message: "unimplemented handler",
	}, nil
}

// Helper functions
func (s *Service) generateTokenResponse(user *models.User) (*a.TokenResponse, error) {
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	return &a.TokenResponse{
		AccessToken:  accessToken.Token,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) generateTokens(user *models.User) (*token.AccessToken, *models.RefreshToken, error) {
	var wg sync.WaitGroup
	var refreshToken *models.RefreshToken
	var accessToken *token.AccessToken
	var refreshErr, accessErr error

	wg.Add(2)

	go func() {
		defer wg.Done()
		refreshToken, refreshErr = s.tokenSrv.CreateRefreshToken(user)
	}()

	go func() {
		defer wg.Done()
		accessToken, accessErr = s.tokenSrv.CreateAccessToken(user)
	}()

	wg.Wait()

	if refreshErr != nil {
		return nil, nil, fmt.Errorf("error create refresh_token: %w", refreshErr)
	}
	if accessErr != nil {
		return nil, nil, fmt.Errorf("error create access_token: %w", accessErr)
	}

	return accessToken, refreshToken, nil
}
