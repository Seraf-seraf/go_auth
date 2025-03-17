package auth

import (
	"context"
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
	InternalServerErr = status.Error(codes.Internal, "внутрення ошибка сервера")
)

func (s *Service) Register(_ context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при поиске пользователя по email")
		return nil, InternalServerErr
	}

	if user != nil {
		return nil, models.ErrEmailAlreadyExists
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.log.WithError(err).Error("Ошибка хеширования пароля")
		return nil, InternalServerErr
	}

	user = &models.User{
		Email:    req.Email,
		Password: string(password),
	}

	if user, err = s.userRepo.CreateUser(user); err != nil {
		s.log.WithError(err).Error("Ошибка при создании пользователя")
		return nil, InternalServerErr
	}

	refreshToken, err := s.tokenSrv.CreateRefreshToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании refresh_token")
		return nil, InternalServerErr
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании access_token")
		return nil, InternalServerErr
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) Login(_ context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при поиске пользователя по email")
		return nil, InternalServerErr
	}

	if user == nil {
		return nil, models.ErrInvalidCredentials
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании access_token")
		return nil, InternalServerErr
	}

	refreshToken, err := s.tokenSrv.CreateRefreshToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании refresh_token")
		return nil, InternalServerErr
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) Logout(ctx context.Context, _ *a.LogoutRequest) (*a.LogoutResponse, error) {
	authToken, ok := ctx.Value("token").(string)
	if !ok {
		return nil, models.ErrUnauthenticated
	}

	parsedToken, err := s.tokenSrv.ParseToken(authToken)
	if err != nil {
		s.log.WithError(err).Error("Ошибка разбора токена")
		return nil, models.ErrUnauthenticated
	}

	if !parsedToken.Valid {
		return nil, models.ErrUnauthenticated
	}

	userID, err := parsedToken.Claims.GetSubject()
	if err != nil {
		s.log.WithError(err).Error("Ошибка получения userID из токена")
		return nil, InternalServerErr
	}

	parsedID, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		s.log.WithError(err).Error("Ошибка конвертации userID в uint")
		return nil, InternalServerErr
	}

	user, err := s.userRepo.FindById(uint(parsedID))
	if err != nil {
		s.log.WithError(err).Error("Ошибка поиска пользователя в базе")
		return nil, InternalServerErr
	}

	if user == nil {
		return nil, models.ErrUserNotFound
	}

	if err = s.tokenSrv.DeleteUserTokens(user); err != nil {
		s.log.WithError(err).Error("Ошибка удаления токенов пользователя")
		return nil, InternalServerErr
	}

	if err = s.tokenSrv.AddTokenToBlacklist(parsedToken.Raw); err != nil {
		s.log.WithError(err).Error("Ошибка добавления токена в черный список")
		return nil, InternalServerErr
	}

	return &a.LogoutResponse{Message: "Выход выполнен"}, nil
}

func (s *Service) RefreshAccessToken(ctx context.Context, _ *a.RefreshAccessTokenRequest) (*a.TokenResponse, error) {
	refreshToken, ok := ctx.Value("token").(string)
	if !ok {
		return nil, models.ErrUnauthenticated
	}

	validRefreshToken, err := s.tokenSrv.GetValidRefreshToken(refreshToken)
	if err != nil {
		s.log.WithError(err).Error("Ошибка во время валидации refresh токена")
		return nil, InternalServerErr
	}

	if validRefreshToken == nil {
		return nil, models.ErrUnauthenticated
	}

	user, err := s.userRepo.FindById(validRefreshToken.UserID)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при поиске пользователя по ID")
		return nil, InternalServerErr
	}

	if user == nil {
		return nil, models.ErrUserNotFound
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании access_token")
		return nil, InternalServerErr
	}

	newRefreshToken, err := s.tokenSrv.CreateRefreshToken(user)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при создании нового refresh_token")
		return nil, InternalServerErr
	}

	err = s.tokenSrv.DeleteRefreshToken(validRefreshToken)
	if err != nil {
		s.log.WithError(err).Error("Ошибка при удалении старого refresh токена")
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken.Token,
	}, nil
}

func (s *Service) GetPublicKey(context.Context, *a.GetPublicKeyRequest) (*a.GetPublicKeyResponse, error) {
	jwk, err := s.tokenSrv.GenerateJWK()
	if err != nil {
		s.log.WithError(err).Error("ошибка генерации jwk")
		return nil, InternalServerErr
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

func (s *Service) GetResetPasswordToken(context.Context, *a.GenerateResetPasswordTokenRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}

func (s *Service) ResetPassword(context.Context, *a.ResetPasswordRequest) (*a.ResetPasswordResponse, error) {
	return &a.ResetPasswordResponse{}, nil
}
