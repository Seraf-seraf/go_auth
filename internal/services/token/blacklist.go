package token

func (s *Service) AddTokenToBlacklist(token string) error {
	err := s.blackListTokenRepository.AddToken(token)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) IsBlocked(token string) (bool, error) {
	blocked, err := s.blackListTokenRepository.IsBlocked(token)
	if err != nil {
		return true, err
	}

	return blocked, nil
}
