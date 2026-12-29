package main

import (
	"fmt"
	"slices"
	"sync"
)

type InMemoryMapStore struct {
	// Values are replaced, never mutated, so readers can clone after unlocking.
	mu    sync.RWMutex
	store map[string][]byte
}

func newInMemoryMapStore(initialState map[string][]byte) (*InMemoryMapStore, error) {
	inMemoryMapStore := &InMemoryMapStore{store: make(map[string][]byte)}

	for k, v := range initialState {
		if err := validateKeyLength(k); err != nil {
			return nil, err
		}
		if err := validateValueLength(v); err != nil {
			return nil, err
		}
		inMemoryMapStore.store[k] = slices.Clone(v)
	}

	return inMemoryMapStore, nil
}

func (s *InMemoryMapStore) get(key string) ([]byte, error) {
	if err := validateKeyLength(key); err != nil {
		return nil, err
	}
	s.mu.RLock()
	v, ok := s.store[key]
	s.mu.RUnlock()
	if ok {
		return slices.Clone(v), nil
	}
	return nil, fmt.Errorf("failed to get key %q: %w", key, errNotFound)
}

func (s *InMemoryMapStore) put(key string, value []byte) error {
	if err := validateKeyLength(key); err != nil {
		return err
	}
	if err := validateValueLength(value); err != nil {
		return err
	}
	owned := slices.Clone(value)
	s.mu.Lock()
	s.store[key] = owned
	s.mu.Unlock()
	return nil
}

func (s *InMemoryMapStore) delete(key string) error {
	if err := validateKeyLength(key); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.store[key]; !ok {
		return fmt.Errorf("failed to delete key %q: %w", key, errNotFound)
	}
	delete(s.store, key)
	return nil
}
