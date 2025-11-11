package passwordhistory

import (
	"context"
	"errors"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo         interfaces.PasswordHistoryRepository
	historyLimit int
}

var (
	ErrPasswordHistoryRepoIsNil = errors.New("password history repository is nil")
	ErrUserIsNil                = errors.New("user is nil")
)

func NewService(repo interfaces.PasswordHistoryRepository, limit int) (*Service, error) {
	if repo == nil {
		return nil, ErrPasswordHistoryRepoIsNil
	}

	if limit <= 0 {
		limit = 1
	}

	return &Service{
		repo:         repo,
		historyLimit: limit,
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

	if err := s.repo.SavePasswordHash(ctx, user.ID, passwordHash); err != nil {
		return err
	}

	return s.repo.TrimPasswordHistory(ctx, user.ID, s.historyLimit)
}
