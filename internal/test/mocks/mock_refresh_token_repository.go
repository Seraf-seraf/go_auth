package mocks

import (
	"context"
	"sort"
	"sync"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type refreshTokenRepository struct {
	tokenStore struct {
		tokens map[string]*models.RefreshToken
		mu     sync.RWMutex
	}
	limitRefreshTokens int
}

func NewRefreshTokenRepository() interfaces.RefreshTokenRepository {
	return &refreshTokenRepository{
		tokenStore: struct {
			tokens map[string]*models.RefreshToken
			mu     sync.RWMutex
		}{
			tokens: make(map[string]*models.RefreshToken),
		},
		limitRefreshTokens: 3,
	}
}

func (r *refreshTokenRepository) CreateRefreshToken(
	_ context.Context,
	token *models.RefreshToken,
) (*models.RefreshToken, error) {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()
	r.tokenStore.tokens[token.Token] = token
	return token, nil
}

func (r *refreshTokenRepository) FindRefreshToken(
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

func (r *refreshTokenRepository) DeleteRefreshToken(
	_ context.Context,
	token *models.RefreshToken,
) error {
	r.tokenStore.mu.Lock()
	defer r.tokenStore.mu.Unlock()

	delete(r.tokenStore.tokens, token.Token)
	return nil
}

func (r *refreshTokenRepository) DeleteOldestUserToken(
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

	if len(userTokens) <= r.limitRefreshTokens {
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

	tokensToDelete := userTokens[:len(userTokens)-r.limitRefreshTokens]
	for _, token := range tokensToDelete {
		delete(r.tokenStore.tokens, token.Token)
	}

	return nil
}

func (r *refreshTokenRepository) DeleteUserTokens(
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

func (r *refreshTokenRepository) WithTx(_ *gorm.DB) interfaces.RefreshTokenRepository {
	return nil
}
