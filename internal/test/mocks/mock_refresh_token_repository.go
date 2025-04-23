package mock

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories"
	"sort"
	"sync"
)

type RefreshTokenRepository struct {
	tokenStore struct {
		mu     sync.RWMutex
		tokens map[string]*models.RefreshToken
	}
}

func NewRefreshTokenRepository() *RefreshTokenRepository {
	return &RefreshTokenRepository{
		tokenStore: struct {
			mu     sync.RWMutex
			tokens map[string]*models.RefreshToken
		}{
			tokens: make(map[string]*models.RefreshToken),
		},
	}
}

func (r *RefreshTokenRepository) CreateRefreshToken(
	_ context.Context,
	token *models.RefreshToken,
) (*models.RefreshToken, error) {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()
	r.tokenStore.tokens[token.Token] = token
	return token, nil
}

func (r *RefreshTokenRepository) FindRefreshToken(
	_ context.Context,
	token string,
) (*models.RefreshToken, error) {
	r.tokenStore.mu.RLock()
	defer r.tokenStore.mu.RUnlock()

	if t, exists := r.tokenStore.tokens[token]; exists {
		return t, nil
	}

	return nil, models.ErrRefreshTokenNotFound
}

func (r *RefreshTokenRepository) DeleteRefreshToken(
	_ context.Context,
	token *models.RefreshToken,
) error {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()

	delete(r.tokenStore.tokens, token.Token)
	return nil
}

func (r *RefreshTokenRepository) DeleteOldestUserToken(
	_ context.Context,
	user *models.User,
) error {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()

	var userTokens []*models.RefreshToken
	for _, token := range r.tokenStore.tokens {
		if token.UserID == user.ID {
			userTokens = append(userTokens, token)
		}
	}

	if len(userTokens) <= repositories.LimitRefreshTokens {
		return nil
	}

	sort.Slice(userTokens, func(i, j int) bool {
		if userTokens[i].CreatedAt == nil {
			return true
		}

		if userTokens[j].CreatedAt == nil {
			return false
		}

		return userTokens[i].CreatedAt.Before(*userTokens[j].CreatedAt)
	})

	tokensToDelete := userTokens[:len(userTokens)-repositories.LimitRefreshTokens]
	for _, token := range tokensToDelete {
		delete(r.tokenStore.tokens, token.Token)
	}

	return nil
}

func (r *RefreshTokenRepository) DeleteUserTokens(
	_ context.Context,
	user *models.User,
) error {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()

	for token, t := range r.tokenStore.tokens {
		if t.UserID == user.ID {
			delete(r.tokenStore.tokens, token)
		}
	}
	return nil
}
