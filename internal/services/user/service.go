package user

import (
	"context"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	u "gitlab.event-horizon.systems/tasurtspb/sso_grpc_definitions/gen/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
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

	if userID != uint(req.Id) {
		return nil, status.Error(codes.PermissionDenied, "Permission denied")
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
