package token

import (
	"context"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/utils"
)

func (s *Service) RotateKeys(ctx context.Context) error {
	privateKey, publicKey, err := utils.GenerateNewKeys()
	if err != nil {
		return err
	}

	s.privateKey, s.publicKey = privateKey, publicKey

	newJwk, err := s.CreateNewJwk(ctx)
	if err != nil {
		return err
	}

	err = s.jwkRepo.SaveJwk(ctx, newJwk)
	if err != nil {
		return err
	}

	s.lastKid = newJwk.Kid

	return nil
}
