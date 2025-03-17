package auth

import (
	"context"
	"fmt"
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
	"sync"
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

var (
	ErrNotFound = status.Error(codes.NotFound, "ресурс не найден")
)

func (s *Service) Register(_ context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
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
		return nil, fmt.Errorf("error create user: %w", err)
	}

	return s.generateTokenResponse(createdUser)
}

func (s *Service) Login(_ context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("error during find user by email: %w", err)
	}
	if user == nil {
		return nil, models.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	return s.generateTokenResponse(user)
}

func (s *Service) Logout(ctx context.Context, _ *a.LogoutRequest) (*a.LogoutResponse, error) {
	authToken, err := s.extractTokenFromContext(ctx)
	if err != nil {
		return nil, err
	}

	parsedToken, err := s.tokenSrv.ParseToken(authToken)
	if err != nil || !parsedToken.Valid {
		return nil, models.ErrUnauthenticated
	}

	userID, err := parsedToken.Claims.GetSubject()
	if err != nil {
		return nil, fmt.Errorf("error get subject from token: %w", err)
	}
	parsedID, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error convert subject to uint: %w", err)
	}

	user, err := s.userRepo.FindById(uint(parsedID))
	if err != nil {
		return nil, fmt.Errorf("error find user by id: %w", err)
	}

	if user == nil {
		return nil, models.ErrUserNotFound
	}

	if err = s.tokenSrv.DeleteUserTokens(user); err != nil {
		return nil, fmt.Errorf("error delete user tokens: %w", err)
	}

	if err = s.tokenSrv.AddTokenToBlacklist(parsedToken.Raw); err != nil {
		return nil, fmt.Errorf("error add token to blacklist: %w", err)
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshAccessToken(ctx context.Context, _ *a.RefreshAccessTokenRequest) (*a.TokenResponse, error) {
	refreshToken, err := s.extractTokenFromContext(ctx)
	if err != nil {
		return nil, err
	}

	validRefreshToken, err := s.tokenSrv.GetValidRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("error get valid refresh token: %w", err)
	}

	if validRefreshToken == nil {
		return nil, models.ErrUnauthenticated
	}

	user, err := s.userRepo.FindById(validRefreshToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("error find user by id: %w", err)
	}
	if user == nil {
		return nil, ErrNotFound
	}

	newAccessToken, newRefreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	err = s.tokenSrv.DeleteRefreshToken(validRefreshToken)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при удалении старого refresh токена")
	}

	return &a.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken.Token,
	}, nil
}

func (s *Service) GetPublicKey(_ context.Context, _ *a.GetPublicKeyRequest) (*a.GetPublicKeyResponse, error) {
	jwk, err := s.tokenSrv.GenerateJWK()
	if err != nil {
		return nil, fmt.Errorf("error generate jwk: %w", err)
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

func (s *Service) GetResetPasswordToken(ctx context.Context, _ *a.GenerateResetPasswordTokenRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{
		Message: "unimplemented handler",
	}, nil
}

func (s *Service) ResetPassword(_ context.Context, _ *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{
		Message: "unimplemented handler",
	}, nil
}

// Helper functions

func (s *Service) extractTokenFromContext(ctx context.Context) (string, error) {
	t, ok := ctx.Value("token").(string)
	if !ok {
		return "", models.ErrUnauthenticated
	}
	return t, nil
}

func (s *Service) generateTokenResponse(user *models.User) (*a.TokenResponse, error) {
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) generateTokens(user *models.User) (string, *models.RefreshToken, error) {
	var wg sync.WaitGroup
	var refreshToken *models.RefreshToken
	var accessToken string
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
		return "", nil, fmt.Errorf("error create refresh_token: %w", refreshErr)
	}
	if accessErr != nil {
		return "", nil, fmt.Errorf("error create access_token: %w", accessErr)
	}

	return accessToken, refreshToken, nil
}
