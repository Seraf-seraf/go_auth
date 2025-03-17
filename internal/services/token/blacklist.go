package token

import (
	"fmt"
)

func (s *Service) AddTokenToBlacklist(token string) error {
	err := s.blackListTokenRepository.AddToken(token)
	if err != nil {
		return fmt.Errorf("ошибка при записи токена в blacklist: %w", err)
	}

	return nil
}

func (s *Service) IsBlocked(token string) (bool, error) {
	blocked, err := s.blackListTokenRepository.IsBlocked(token)
	if err != nil {
		return true, fmt.Errorf("ошибка при проверке токена в blacklist: %w", err)
	}

	return blocked, nil
}
