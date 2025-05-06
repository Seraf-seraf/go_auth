package user

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/user"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	u.UserServer
	userRepo interfaces.UserRepository
}

func NewUserService(
	userRepo interfaces.UserRepository,
) u.UserServer {
	return &Service{
		userRepo: userRepo,
	}
}

func (s *Service) UpdateUser(ctx context.Context, req *u.UpdateUserRequest) (*u.UpdateUserResponse, error) {
	userID, ok := ctx.Value("userID").(uint)
	if !ok {
		return nil, status.Error(codes.Internal, "user ID not found")
	}

	if userID != uint(req.ID) {
		return nil, status.Error(codes.PermissionDenied, "Permission denied")
	}

	if err := req.ValidateAll(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existingUser, err := s.userRepo.FindById(ctx, uint(req.ID))
	if err != nil {
		return nil, models.ErrUnauthenticated
	}

	if req.Email != nil {
		existingUser.Email = *req.Email
	}

	if req.NewPassword != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		existingUser.Password = string(hashedPassword)
	}

	_, err = s.userRepo.UpdateUser(ctx, existingUser)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &u.UpdateUserResponse{
		Data: &u.UserDTO{
			ID:        uint64(existingUser.ID),
			Email:     existingUser.Email,
			CreatedAt: existingUser.CreatedAt.UTC().String(),
			UpdatedAt: existingUser.UpdatedAt.UTC().String(),
		},
	}, nil
}
