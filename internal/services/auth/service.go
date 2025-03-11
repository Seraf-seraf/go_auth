package auth

import (
	"context"
	a "gitlab.event-horizon.systems/serafim/gen-go/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/validator"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/repositories"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/token"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type Service struct {
	a.AuthServer
	cfg                    *config.Config
	refreshTokenRepo       repositories.RefreshTokenRepository
	resetPasswordTokenRepo repositories.ResetPasswordTokenRepository
	userRepo               repositories.UserRepository
	tokenSrv               *token.Service
	db                     *database.DBClient
}

func NewAuthService(cfg *config.Config) a.AuthServer {
	log := logger.GetLogger(cfg)

	dbClient, err := database.NewDBClient(cfg)
	if err != nil {
		log.Error(err)
		return nil
	}

	refreshTokenRepo, err := repositories.NewRefreshTokenRepository(dbClient.DB)
	if err != nil {
		log.Error(err)
		return nil
	}

	resetPasswordTokenRepo, err := repositories.NewResetPasswordTokenRepository(dbClient.DB)
	if err != nil {
		log.Error(err)
		return nil
	}

	userRepo, err := repositories.NewUserRepository(dbClient.DB)
	if err != nil {
		log.Error(err)
		return nil
	}

	tokenSrv, err := token.NewTokenService(cfg)
	if err != nil {
		log.Error(err)
		return nil
	}

	return &Service{
		cfg:                    cfg,
		refreshTokenRepo:       refreshTokenRepo,
		resetPasswordTokenRepo: resetPasswordTokenRepo,
		userRepo:               userRepo,
		tokenSrv:               tokenSrv,
		db:                     dbClient,
	}
}

func (s *Service) Register(ctx context.Context, req *a.RegisterRequest) (*a.TokenResponse, error) {
	if !validator.ValidateEmail(req.Email) {
		return nil, validator.ErrValidationEmail
	}

	var user *models.User
	var refreshToken *models.RefreshToken

	log := logger.GetLogger(s.cfg)

	err := s.db.DB.Transaction(func(tx *gorm.DB) error {
		defer func() {
			if r := recover(); r != nil {
				log.Error("Паника в транзакции: ", r)
			}
		}()

		userRepo, err := repositories.NewUserRepository(tx)
		if err != nil {
			log.Error(err)
			return err
		}

		if user, err = userRepo.FindByEmail(req.Email); err != nil || user != nil {
			if err != nil {
				return err
			}

			if user != nil {
				return models.ErrEmailAlreadyExists
			}
		}

		refreshTokenRepo, err := repositories.NewRefreshTokenRepository(tx)
		if err != nil {
			log.Error(err)
			return err
		}

		password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Error(err)
			return status.Error(codes.Internal, "ошибка хеширования пароля")
		}

		user = &models.User{
			Email:    req.Email,
			Password: string(password),
		}

		if user, err = userRepo.CreateUser(user); err != nil {
			log.Error(err)
			return status.Error(codes.Internal, "ошибка при сохранении пользователя")
		}

		refreshToken, err = s.tokenSrv.CreateRefreshToken(user)
		if err != nil {
			log.Error(err)
			return status.Error(codes.Internal, "ошибка при создании refresh токена")
		}

		if refreshToken, err = refreshTokenRepo.CreateRefreshToken(refreshToken); err != nil {
			log.Error(err)
			return status.Error(codes.Internal, "ошибка при сохранении refresh токена")
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	accessToken, err := s.tokenSrv.CreateAccessToken(user)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &a.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}

func (s *Service) Login(ctx context.Context, req *a.LoginRequest) (*a.TokenResponse, error) {
	log := logger.GetLogger(s.cfg)

	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		log.Error(err)
		return nil, status.Error(codes.NotFound, err.Error())
	}

	if user == nil {
		return nil, nil
	}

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
