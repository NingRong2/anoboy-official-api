package cache

import (
	"sync"
	"time"
)

type entry struct {
	payload   []byte
	expiresAt time.Time
}

// Store is a lightweight thread-safe in-memory TTL cache for API responses.
type Store struct {
	mu         sync.RWMutex
	maxEntries int
	items      map[string]entry
}

func New(maxEntries int) *Store {
	if maxEntries <= 0 {
		maxEntries = 2000
	}
	return &Store{
		maxEntries: maxEntries,
		items:      make(map[string]entry, 256),
	}
}

func (s *Store) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	e, ok := s.items[key]
	s.mu.RUnlock()
	if !ok || time.Now().After(e.expiresAt) {
		if ok {
			s.mu.Lock()
			delete(s.items, key)
			s.mu.Unlock()
		}
		return nil, false
	}
	return e.payload, true
}

func (s *Store) Set(key string, payload []byte, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.items) >= s.maxEntries {
		now := time.Now()
		for k, v := range s.items {
			if now.After(v.expiresAt) {
				delete(s.items, k)
			}
		}
		// If still full, evict a small batch
		if len(s.items) >= s.maxEntries {
			n := 0
			for k := range s.items {
				delete(s.items, k)
				n++
				if n >= 100 {
					break
				}
			}
		}
	}

	cp := make([]byte, len(payload))
	copy(cp, payload)
	s.items[key] = entry{
		payload:   cp,
		expiresAt: time.Now().Add(ttl),
	}
}
