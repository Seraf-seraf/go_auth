package repositories

import "sync"

type MockBlackListTokenRepository struct{}

var blackList = struct {
	mu   sync.RWMutex
	list map[string]bool
}{
	list: make(map[string]bool),
}

func (r *MockBlackListTokenRepository) AddToken(token string) error {
	blackList.mu.Lock()
	defer blackList.mu.Unlock()
	blackList.list[token] = true
	return nil
}

func (r *MockBlackListTokenRepository) IsBlocked(token string) (bool, error) {
	blackList.mu.RLock()
	defer blackList.mu.RUnlock()
	return blackList.list[token], nil
}
