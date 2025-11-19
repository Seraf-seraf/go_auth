package user

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/passwordhistory"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/v2/gen/user"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	u.UserServer
	userRepo           interfaces.UserRepository
	passwordHistorySvc *passwordhistory.Service
	refreshTokenRepo   interfaces.RefreshTokenRepository
}

func NewUserService(
	userRepo interfaces.UserRepository,
	passwordHistorySvc *passwordhistory.Service,
	refreshTokenRepo interfaces.RefreshTokenRepository,
) u.UserServer {
	return &Service{
		userRepo:           userRepo,
		passwordHistorySvc: passwordHistorySvc,
		refreshTokenRepo:   refreshTokenRepo,
	}
}

func (s *Service) UpdateUser(ctx context.Context, req *u.UpdateUserRequest) (*u.UpdateUserResponse, error) {
	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, status.Error(codes.Internal, "user ID not found")
	}

	if userID != uint(req.Id) {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindById(ctx, uint(req.Id))
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	if req.Email != nil {
		existingUser.Email = *req.Email
	}

	_, err = s.userRepo.UpdateUser(ctx, existingUser)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &u.UpdateUserResponse{
		Data: &u.UserDTO{
			Id:        uint64(existingUser.ID),
			Email:     existingUser.Email,
			CreatedAt: timestamppb.New(existingUser.CreatedAt),
			UpdatedAt: timestamppb.New(existingUser.UpdatedAt),
		},
	}, nil
}

func (s *Service) UpdateUserPassword(ctx context.Context, req *u.UpdatePasswordRequest) (*u.UpdatePasswordResponse, error) {
	const appCtx = "services.user.Service.UpdateUserPassword"
	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, status.Error(codes.Internal, "user ID not found")
	}

	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindById(ctx, uint(req.Id))
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	latestPassword, err := s.passwordHistorySvc.GetLatestPassword(ctx, existingUser)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	cfg := config.MustLoad()
	now := time.Now()
	minAge := cfg.Auth.MinPasswordAge
	allowedChangeTime := latestPassword.CreatedAt.Add(minAge)
	formatted := utils.FormatRuDate(allowedChangeTime)

	if !existingUser.CanForceUpdatePassword {
		if userID != uint(req.Id) {
			return nil, status.Error(codes.PermissionDenied, "permission denied")
		}

		if now.Before(allowedChangeTime) {
			return nil, status.Error(
				codes.PermissionDenied,
				fmt.Sprintf("смена пароля возможна не чаще одного раза в %d часов. Изменение пароля будет доступно: %s", minAge, formatted),
			)
		}
	}

	if err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(req.CurrentPassword)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	if req.Password != req.PasswordConfirmation {
		return nil, status.Error(codes.InvalidArgument, "пароли не совпадают")
	}

	inHistory, err := s.passwordHistorySvc.IsPasswordInHistory(ctx, existingUser, []byte(req.Password))
	if err != nil {
		zap.L().Error(appCtx+": check history failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось проверить историю паролей")
	}

	if inHistory {
		return nil, status.Error(codes.InvalidArgument, "нельзя использовать последние пароли")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	existingUser.Password = string(hashedPassword)

	_, err = s.userRepo.UpdateUser(ctx, existingUser)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, existingUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось обновить историю паролей")
	}

	if err = s.refreshTokenRepo.DeleteUserTokens(ctx, existingUser); err != nil {
		zap.L().Error(appCtx+": delete refresh tokens failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось завершить активные сессии")
	}

	return &u.UpdatePasswordResponse{
		Data: &u.UserDTO{
			Id:        uint64(existingUser.ID),
			Email:     existingUser.Email,
			CreatedAt: timestamppb.New(existingUser.CreatedAt),
			UpdatedAt: timestamppb.New(existingUser.UpdatedAt),
		},
	}, nil
}

func (s *Service) ActivateUser(ctx context.Context, req *u.ActivateUserRequest) (*u.UpdatePasswordResponse, error) {
	const appCtx = "services.user.Service.ActivateUser"
	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindById(ctx, uint(req.Id))
	if err != nil {
		return nil, err
	}

	if existingUser.IsActive {
		return nil, status.Error(codes.FailedPrecondition, "пользователь уже активирован")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(req.CurrentPassword)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	if req.Password != req.PasswordConfirmation {
		return nil, status.Error(codes.InvalidArgument, "пароли не совпадают")
	}

	inHistory, err := s.passwordHistorySvc.IsPasswordInHistory(ctx, existingUser, []byte(req.Password))
	if err != nil {
		zap.L().Error(appCtx+": check history failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось проверить историю паролей")
	}

	if inHistory {
		return nil, status.Error(codes.InvalidArgument, "нельзя использовать последние пароли")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, status.Error(codes.Internal, err.Error())
	}

	existingUser.Password = string(hashedPassword)
	existingUser.IsActive = true

	if _, err = s.userRepo.UpdateUser(ctx, existingUser); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, existingUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось обновить историю паролей")
	}

	if err = s.refreshTokenRepo.DeleteUserTokens(ctx, existingUser); err != nil {
		zap.L().Error(appCtx+": delete refresh tokens failed", zap.Error(err))
		return nil, status.Error(codes.Internal, "не удалось завершить активные сессии")
	}

	return &u.UpdatePasswordResponse{
		Data: &u.UserDTO{
			Id:        uint64(existingUser.ID),
			Email:     existingUser.Email,
			CreatedAt: timestamppb.New(existingUser.CreatedAt),
			UpdatedAt: timestamppb.New(existingUser.UpdatedAt),
		},
	}, nil
}
