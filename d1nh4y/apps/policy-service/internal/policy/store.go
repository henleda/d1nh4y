package policy

import (
	"errors"
	"sync"
	"time"
)

// ErrNotFound is returned when a policy cannot be located by the store.
var ErrNotFound = errors.New("policy not found")

// Store defines behavior for persisting policies.
type Store interface {
	List() ([]Policy, error)
	Create(input Policy) (Policy, error)
	Get(id string) (Policy, error)
	Delete(id string) error
}

// InMemoryStore implements Store using an in-process map protected by a mutex.
type InMemoryStore struct {
	mu       sync.RWMutex
	policies map[string]Policy
}

// NewInMemoryStore returns an initialized store.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		policies: map[string]Policy{},
	}
}

// List returns all policies currently stored.
func (s *InMemoryStore) List() ([]Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	results := make([]Policy, 0, len(s.policies))
	for _, p := range s.policies {
		results = append(results, p)
	}
	return results, nil
}

// Create persists a new policy record.
func (s *InMemoryStore) Create(input Policy) (Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	input.CreatedAt = now
	input.UpdatedAt = now
	input.Version = 1

	if input.ID == "" {
		input.ID = generateID()
	}

	s.policies[input.ID] = input
	return input, nil
}

// Get retrieves a policy by ID.
func (s *InMemoryStore) Get(id string) (Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	policy, ok := s.policies[id]
	if !ok {
		return Policy{}, ErrNotFound
	}
	return policy, nil
}

// Delete removes a policy by ID.
func (s *InMemoryStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.policies[id]; !ok {
		return ErrNotFound
	}
	delete(s.policies, id)
	return nil
}

