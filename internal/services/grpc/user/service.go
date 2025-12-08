package user

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	pkgerrors "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/errors"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/passwordhistory"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/v1/user"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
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

func (s *Service) GetUser(ctx context.Context, req *u.GetUserRequest) (*u.GetUserResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	requestedID := uint(req.Id)
	if uint64(requestedID) != req.Id {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, "invalid user id").GRPCError()
	}

	user, err := s.userRepo.FindById(ctx, requestedID)
	if err != nil {
		return nil, err
	}

	return &u.GetUserResponse{Data: buildUserDTO(user)}, nil
}

func (s *Service) UpdateUser(ctx context.Context, req *u.UpdateUserRequest) (*u.UpdateUserResponse, error) {
	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, pkgerrors.NewInternalError("user ID not found").GRPCError()
	}

	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	existingUser, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, models.ErrUserNotFound
	}

	if req.Email != nil {
		existingUser.Email = *req.Email
	}

	_, err = s.userRepo.UpdateUser(ctx, existingUser)
	if err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	return &u.UpdateUserResponse{Data: buildUserDTO(existingUser)}, nil
}

func (s *Service) UpdateUserPassword(ctx context.Context, req *u.UpdatePasswordRequest) (*u.UpdatePasswordResponse, error) {
	const appCtx = "services.user.Service.UpdateUserPassword"
	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, pkgerrors.NewInternalError("user ID not found").GRPCError()
	}

	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	requester, err := s.userRepo.FindById(ctx, userID)
	if err != nil {
		return nil, models.ErrUserNotFound
	}

	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, models.ErrUserNotFound
	}

	latestPassword, err := s.passwordHistorySvc.GetLatestPassword(ctx, existingUser)
	if err != nil {
		return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
	}

	cfg := config.MustLoad()
	now := time.Now()
	minAge := cfg.Auth.MinPasswordAge
	allowedChangeTime := existingUser.PasswordChangeAvailableTime(latestPassword, minAge)

	isAdmin := requester.CanForceUpdatePassword

	if !isAdmin && !existingUser.CanForceUpdatePassword {
		if userID != existingUser.ID {
			return nil, pkgerrors.NewAuthError(codes.PermissionDenied, "permission denied").GRPCError()
		}

		if allowedChangeTime != nil && now.Before(*allowedChangeTime) {
			formatted := utils.FormatRuDate(*allowedChangeTime)
			hours := int(minAge.Hours())
			message := fmt.Sprintf("смена пароля возможна не чаще одного раза в %d часов. Изменение пароля будет доступно: %s", hours, formatted)
			return nil, pkgerrors.NewChangePasswordError(codes.PermissionDenied, message).GRPCError()
		}
	}

	requiresCurrentPassword := !isAdmin || userID == existingUser.ID
	if requiresCurrentPassword {
		if err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(req.CurrentPassword)); err != nil {
			return nil, models.ErrInvalidCredentials
		}
	}

	if req.Password != req.PasswordConfirmation {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, "пароли не совпадают").GRPCError()
	}

	inHistory, err := s.passwordHistorySvc.IsPasswordInHistory(ctx, existingUser, []byte(req.Password))
	if err != nil {
		zap.L().Error(appCtx+": check history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось проверить историю паролей").GRPCError()
	}

	if inHistory {
		return nil, pkgerrors.NewChangePasswordError(codes.InvalidArgument, "нельзя использовать последние пароли").GRPCError()
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
	}

	existingUser.Password = string(hashedPassword)
	existingUser.UpdatePasswordSchedule(now, cfg.Auth.MinPasswordAge, cfg.Auth.MaxPasswordAge)
	if isAdmin && userID == existingUser.ID {
		existingUser.CanForceUpdatePassword = true
	}

	_, err = s.userRepo.UpdateUser(ctx, existingUser)
	if err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, existingUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось обновить историю паролей").GRPCError()
	}

	if err = s.refreshTokenRepo.DeleteUserTokens(ctx, existingUser); err != nil {
		zap.L().Error(appCtx+": delete refresh tokens failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось завершить активные сессии").GRPCError()
	}

	return &u.UpdatePasswordResponse{Data: buildUserDTO(existingUser)}, nil
}

func (s *Service) ActivateUser(ctx context.Context, req *u.ActivateUserRequest) (*u.UpdatePasswordResponse, error) {
	const appCtx = "services.user.Service.ActivateUser"
	if err := req.ValidateAll(); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(req.CurrentPassword)); err != nil {
		return nil, models.ErrInvalidCredentials
	}

	now := time.Now()
	var latestPassword *models.PasswordHistory
	if existingUser.IsActive && existingUser.PasswordChangeDueAt == nil {
		latestPassword, err = s.passwordHistorySvc.GetLatestPassword(ctx, existingUser)
		if err != nil {
			return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
		}
	}

	if existingUser.IsActive {
		realDue := existingUser.PasswordChangeDueTime(latestPassword)
		if realDue == nil {
			return nil, pkgerrors.NewAuthError(codes.FailedPrecondition, "пользователь уже активирован").GRPCError()
		}

		cfg := config.MustLoad()
		earlyDue := realDue.Add(-cfg.Auth.MinPasswordAge)
		if now.Before(earlyDue) {
			return nil, pkgerrors.NewAuthError(codes.FailedPrecondition, "пользователь уже активирован").GRPCError()
		}
	}

	if req.Password != req.PasswordConfirmation {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, "пароли не совпадают").GRPCError()
	}

	inHistory, err := s.passwordHistorySvc.IsPasswordInHistory(ctx, existingUser, []byte(req.Password))
	if err != nil {
		zap.L().Error(appCtx+": check history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось проверить историю паролей").GRPCError()
	}

	if inHistory {
		return nil, pkgerrors.NewChangePasswordError(codes.InvalidArgument, "нельзя использовать последние пароли").GRPCError()
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		zap.L().Error(appCtx+": hash password failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError(err.Error()).GRPCError()
	}

	existingUser.Password = string(hashedPassword)
	existingUser.IsActive = true
	cfg := config.MustLoad()
	existingUser.UpdatePasswordSchedule(now, cfg.Auth.MinPasswordAge, cfg.Auth.MaxPasswordAge)

	if _, err = s.userRepo.UpdateUser(ctx, existingUser); err != nil {
		return nil, pkgerrors.NewAuthError(codes.InvalidArgument, err.Error()).GRPCError()
	}

	if err = s.passwordHistorySvc.StorePasswordHash(ctx, existingUser, string(hashedPassword)); err != nil {
		zap.L().Error(appCtx+": store password history failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось обновить историю паролей").GRPCError()
	}

	if err = s.refreshTokenRepo.DeleteUserTokens(ctx, existingUser); err != nil {
		zap.L().Error(appCtx+": delete refresh tokens failed", zap.Error(err))
		return nil, pkgerrors.NewInternalError("не удалось завершить активные сессии").GRPCError()
	}

	return &u.UpdatePasswordResponse{Data: buildUserDTO(existingUser)}, nil
}

func buildUserDTO(user *models.User) *u.UserDTO {
	if user == nil {
		return nil
	}

	return &u.UserDTO{
		Id:                        uint64(user.ID),
		Email:                     user.Email,
		CreatedAt:                 timestamppb.New(user.CreatedAt),
		UpdatedAt:                 timestamppb.New(user.UpdatedAt),
		PasswordChangeDueAt:       timestampFromPointer(user.PasswordChangeDueAt),
		PasswordChangeAvailableAt: timestampFromPointer(user.PasswordChangeAvailableAt),
		PasswordLastChangedAt:     timestampFromPointer(user.PasswordLastChangedAt),
	}
}

func timestampFromPointer(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}

	return timestamppb.New(*value)
}
