package mock

import "sync"

type BlackListTokenRepository struct {
	blackList struct {
		mu   sync.RWMutex
		list map[string]bool
	}
}

func NewBlackListTokenRepository() *BlackListTokenRepository {
	return &BlackListTokenRepository{
		blackList: struct {
			mu   sync.RWMutex
			list map[string]bool
		}{
			list: make(map[string]bool),
		},
	}
}

func (r *BlackListTokenRepository) AddToken(token string) error {
	r.blackList.mu.Lock()
	defer r.blackList.mu.Unlock()
	r.blackList.list[token] = true
	return nil
}

func (r *BlackListTokenRepository) IsBlocked(token string) (bool, error) {
	r.blackList.mu.RLock()
	defer r.blackList.mu.RUnlock()
	return r.blackList.list[token], nil
}
