package repositories

import (
	"errors"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/models"
	"sync"
)

type MockRefreshTokenRepository struct{}

var tokenStore = struct {
	mu     sync.RWMutex
	tokens map[string]*models.RefreshToken
}{
	tokens: make(map[string]*models.RefreshToken),
}

func (r *MockRefreshTokenRepository) CreateRefreshToken(token *models.RefreshToken) (*models.RefreshToken, error) {
	tokenStore.mu.Lock()
	defer tokenStore.mu.Unlock()
	tokenStore.tokens[token.Token] = token
	return token, nil
}

func (r *MockRefreshTokenRepository) FindRefreshToken(token string) (*models.RefreshToken, error) {
	tokenStore.mu.RLock()
	defer tokenStore.mu.RUnlock()

	if t, exists := tokenStore.tokens[token]; exists {
		return t, nil
	}

	return nil, errors.New("refresh token not found")
}

func (r *MockRefreshTokenRepository) DeleteRefreshToken(token *models.RefreshToken) error {
	tokenStore.mu.Lock()
	defer tokenStore.mu.Unlock()

	delete(tokenStore.tokens, token.Token)
	return nil
}

func (r *MockRefreshTokenRepository) DeleteOldestUserToken(user *models.User) error {
	tokenStore.mu.Lock()
	defer tokenStore.mu.Unlock()

	var oldest *models.RefreshToken
	for _, t := range tokenStore.tokens {
		if t.UserID == user.ID {
			if oldest == nil ||
				(t.CreatedAt != nil && oldest.CreatedAt != nil && t.CreatedAt.Before(*oldest.CreatedAt)) {
				oldest = t
			}
		}
	}

	if oldest != nil {
		delete(tokenStore.tokens, oldest.Token)
	}

	return nil
}

func (r *MockRefreshTokenRepository) DeleteUserTokens(user *models.User) error {
	tokenStore.mu.Lock()
	defer tokenStore.mu.Unlock()

	for token, t := range tokenStore.tokens {
		if t.UserID == user.ID {
			delete(tokenStore.tokens, token)
		}
	}

	return nil
}
