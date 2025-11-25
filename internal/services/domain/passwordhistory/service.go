package passwordhistory

import (
	"context"
	"errors"
	"time"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	repo           interfaces.PasswordHistoryRepository
	historyLimit   int
	maxPasswordAge time.Duration
}

var (
	ErrPasswordHistoryRepoIsNil = errors.New("password history repository is nil")
	ErrUserIsNil                = errors.New("user is nil")
)

func NewService(repo interfaces.PasswordHistoryRepository, limit int, maxPasswordAge time.Duration) (*Service, error) {
	if repo == nil {
		return nil, ErrPasswordHistoryRepoIsNil
	}

	if limit <= 0 {
		limit = 1
	}

	return &Service{
		repo:           repo,
		historyLimit:   limit,
		maxPasswordAge: maxPasswordAge,
	}, nil
}

func (s *Service) IsPasswordInHistory(
	ctx context.Context,
	user *models.User,
	password []byte,
) (bool, error) {
	if user == nil {
		return false, ErrUserIsNil
	}

	history, err := s.repo.GetLatestPasswords(ctx, user.ID, s.historyLimit)
	if err != nil {
		return false, err
	}

	for _, entry := range history {
		if bcrypt.CompareHashAndPassword([]byte(entry.PasswordHash), password) == nil {
			return true, nil
		}
	}

	return false, nil
}

func (s *Service) StorePasswordHash(
	ctx context.Context,
	user *models.User,
	passwordHash string,
) error {
	if user == nil {
		return ErrUserIsNil
	}

	expiresAt := time.Now().Add(s.maxPasswordAge)

	if err := s.repo.SavePasswordHash(ctx, user.ID, passwordHash, expiresAt); err != nil {
		return err
	}

	return s.repo.TrimPasswordHistory(ctx, user.ID, s.historyLimit)
}

func (s *Service) GetLatestPassword(ctx context.Context, user *models.User) (*models.PasswordHistory, error) {
	if user == nil {
		return nil, ErrUserIsNil
	}

	passwords, err := s.repo.GetLatestPasswords(ctx, user.ID, 1)
	if err != nil {
		return nil, err
	}

	if len(passwords) == 0 {
		return nil, status.Error(codes.Internal, "password not found")
	}

	return passwords[0], nil
}
