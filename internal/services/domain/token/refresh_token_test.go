package token_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	token2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/services/domain/token/types"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
)

func TestCreateRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, err := s.NewRefreshToken(ctx, someUser)

	assert.NoError(t, err, "Ошибка при создании refresh_token")
	assert.IsType(t, &models.RefreshToken{}, token, "Не создан refresh_token")
}

func TestDeleteRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, _ := s.NewRefreshToken(ctx, someUser)

	err := s.DeleteRefreshToken(ctx, token)
	assert.NoError(t, err, "Ошибка при удалении токена")
}

func TestGetValidRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	refreshToken, _ := s.NewRefreshToken(ctx, someUser)

	token, err := s.ValidateTokenByType(ctx, refreshToken.Token, token2.RefreshToken)
	assert.NoError(t, err, "Невалидный токен")
	assert.IsType(t, &models.RefreshToken{}, token, "Невалидный токен")
}

func TestFindRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	refreshToken, _ := s.NewRefreshToken(ctx, someUser)

	token, err := s.FindRefreshToken(ctx, refreshToken.Token)
	assert.NoError(t, err, "Невалидный токен")
	assert.IsType(t, &models.RefreshToken{}, token, "Невалидный токен")
}
