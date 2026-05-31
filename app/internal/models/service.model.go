package models

import (
	"beholder/app/internal/constants"
	"sync"
	"time"
)

type Service struct {
	Id           string
	Timer        *MultiTimer[ServiceSignal]
	RegisteredAt time.Time
	mu           sync.RWMutex
}

func (s *Service) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Timer.Reset()
}

func (s *Service) GetTimeoutExpiration(signal constants.Signal) time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()

	exp, ok := s.Timer.GetExpiration(ServiceSignal{
		Id:     s.Id,
		Signal: signal,
	})
	if !ok {
		return time.Time{}
	}

	return exp
}
