package mock

import "sync"

type BlackListTokenRepository struct{}

var blackList = struct {
	mu   sync.RWMutex
	list map[string]bool
}{
	list: make(map[string]bool),
}

func (r *BlackListTokenRepository) AddToken(token string) error {
	blackList.mu.Lock()
	defer blackList.mu.Unlock()
	blackList.list[token] = true
	return nil
}

func (r *BlackListTokenRepository) IsBlocked(token string) (bool, error) {
	blackList.mu.RLock()
	defer blackList.mu.RUnlock()
	return blackList.list[token], nil
}
