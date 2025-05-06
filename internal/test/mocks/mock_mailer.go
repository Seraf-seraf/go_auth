package mocks

import (
	"context"
	"github.com/stretchr/testify/mock"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/mailer"
)

type MailerMock struct {
	mock.Mock
}

func (m *MailerMock) SendEmail(ctx context.Context, message mailer.EmailMessage) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

func (m *MailerMock) SendRecoveryPasswordEmail(ctx context.Context, email string, recoveryLink string) error {
	args := m.Called(ctx, email, recoveryLink)
	return args.Error(0)
}
