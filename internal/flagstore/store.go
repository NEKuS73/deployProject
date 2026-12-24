package flagstore

import (
	"errors"
	"hash/fnv"
	"sync"
)

type Flag struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Rollout int    `json:"rollout"`
}

var (
	ErrInvalidName    = errors.New("flag name must be non-empty")
	ErrInvalidRollout = errors.New("rollout must be between 0 and 100")
)

type Store struct {
	mu    sync.RWMutex
	flags map[string]*Flag
}

func New() *Store {
	return &Store{flags: make(map[string]*Flag)}
}

func (s *Store) Upsert(f Flag) error {
	if f.Name == "" {
		return ErrInvalidName
	}
	if f.Rollout < 0 || f.Rollout > 100 {
		return ErrInvalidRollout
	}
	cp := f
	s.mu.Lock()
	s.flags[f.Name] = &cp
	s.mu.Unlock()
	return nil
}

func (s *Store) Get(name string) (Flag, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.flags[name]
	if !ok {
		return Flag{}, false
	}
	return *f, true
}

func (s *Store) List() []Flag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Flag, 0, len(s.flags))
	for _, f := range s.flags {
		out = append(out, *f)
	}
	return out
}

func Evaluate(f Flag, userID string) bool {
	if !f.Enabled || f.Rollout <= 0 {
		return false
	}
	if f.Rollout >= 100 {
		return true
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(f.Name))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write([]byte(userID))
	return int(h.Sum32()%100) < f.Rollout
}
