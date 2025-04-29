package token_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"testing"
)

func TestCreateRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, err := s.CreateRefreshToken(ctx, someUser)

	assert.NoError(t, err, "Ошибка при создании refresh_token")
	assert.IsType(t, &models.RefreshToken{}, token, "Не создан refresh_token")
}

func TestDeleteRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(ctx, someUser)

	err := s.DeleteRefreshToken(ctx, token)
	assert.NoError(t, err, "Ошибка при удалении токена")
}

func TestGetValidRefreshToken(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(ctx, someUser)

	token, err := s.ValidateRefreshToken(ctx, token.Token)
	assert.NoError(t, err, "Валидный токен не найден")
	assert.IsType(t, &models.RefreshToken{}, token, "Валидный токен не найден")
}

func TestGetValidRefreshToken_whenTokenNotFound(t *testing.T) {
	s := unit.NewTestTokenService(t)
	ctx := context.Background()
	someUser := &models.User{}

	token, _ := s.CreateRefreshToken(ctx, someUser)
	_ = s.DeleteRefreshToken(ctx, token)

	token, err := s.ValidateRefreshToken(ctx, token.Token)
	assert.ErrorIs(t, models.ErrRefreshTokenNotFound, err)
	assert.Nil(t, token, "Токен не был удален")
}
