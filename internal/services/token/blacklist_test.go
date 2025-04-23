package token_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/test/unit"
	"testing"
)

func TestAddTokenToBlacklist(t *testing.T) {
	s := unit.NewTestTokenService(t)
	someUser := &models.User{}
	ctx := context.Background()
	token, _ := s.CreateRefreshToken(ctx, someUser)

	err := s.AddTokenToBlacklist(ctx, token.Token)
	assert.NoError(t, err, "При добавлении токена в черный список возникла ошибка")

	isBlocked, err := s.IsBlocked(ctx, token.Token)
	assert.NoError(t, err, "При проверке токена в черном списке возникла ошибка")
	assert.True(t, isBlocked, "Токен не в черном списке!")
}
