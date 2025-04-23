package token

import "context"

func (s *Service) AddTokenToBlacklist(
	ctx context.Context,
	token string,
) error {
	err := s.blackListTokenRepository.AddToken(ctx, token)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) IsBlocked(
	ctx context.Context,
	token string,
) (bool, error) {
	blocked, err := s.blackListTokenRepository.IsBlocked(ctx, token)
	if err != nil {
		return true, err
	}

	return blocked, nil
}
