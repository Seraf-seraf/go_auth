package mocks

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/models"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/repositories/interfaces"
	"gorm.io/gorm"
	"time"
)

type resetPasswordTokenRepository struct {
	interfaces.ResetPasswordTokenRepository
}

func NewResetPasswordTokenRepository() interfaces.ResetPasswordTokenRepository {
	return &resetPasswordTokenRepository{}
}

func (r *resetPasswordTokenRepository) CreateResetPasswordToken(
	_ context.Context,
	t *models.ResetPasswordToken,
) (*models.ResetPasswordToken, error) {
	return t, nil
}

func (r *resetPasswordTokenRepository) FindResetPasswordToken(
	_ context.Context,
	t string,
) (*models.ResetPasswordToken, error) {
	someUser := &models.User{}

	return &models.ResetPasswordToken{
		ID:        5,
		UserID:    someUser.ID,
		Token:     t,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: nil,
		User:      someUser,
	}, nil
}

func (r *resetPasswordTokenRepository) DeleteResetPasswordToken(
	_ context.Context,
	_ *models.ResetPasswordToken,
) error {
	return nil
}

func (r *resetPasswordTokenRepository) DeleteUserTokens(
	_ context.Context,
	_ *models.User,
) error {
	return nil
}

func (r *resetPasswordTokenRepository) WithTx(_ *gorm.DB) interfaces.ResetPasswordTokenRepository {
	return nil
}
