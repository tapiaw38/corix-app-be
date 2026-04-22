package device

import (
	"sync"
	"time"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusExpired  Status = "expired"
)

type Entry struct {
	Code      string
	Token     string
	Status    Status
	ExpiresAt time.Time
}

type Store struct {
	mu      sync.Mutex
	entries map[string]*Entry
}

func NewStore() *Store {
	s := &Store{entries: make(map[string]*Entry)}
	go s.cleanup()
	return s
}

func (s *Store) Create(code string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[code] = &Entry{
		Code:      code,
		Status:    StatusPending,
		ExpiresAt: time.Now().Add(ttl),
	}
}

func (s *Store) Confirm(code, token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[code]
	if !ok || e.Status != StatusPending || time.Now().After(e.ExpiresAt) {
		return false
	}
	e.Token = token
	e.Status = StatusApproved
	return true
}

func (s *Store) Poll(code string) *Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[code]
	if !ok {
		return nil
	}
	if e.Status == StatusPending && time.Now().After(e.ExpiresAt) {
		e.Status = StatusExpired
	}
	// return a copy to avoid races after unlock
	copy := *e
	return &copy
}

func (s *Store) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		s.mu.Lock()
		for k, e := range s.entries {
			if time.Now().After(e.ExpiresAt.Add(time.Minute)) {
				delete(s.entries, k)
			}
		}
		s.mu.Unlock()
	}
}
