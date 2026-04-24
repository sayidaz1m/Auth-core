package users

import (
	"context"
	"strings"
	"sync"

	autherrors "auth-core/pkg/errors"
)

type MemoryStore struct {
	mu        sync.RWMutex
	byID      map[string]User
	emailToID map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:      make(map[string]User),
		emailToID: make(map[string]string),
	}
}

func (s *MemoryStore) Create(ctx context.Context, user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(user.Email))

	if _, exists := s.emailToID[email]; exists {
		return autherrors.ErrUserAlreadyExists
	}

	user.Email = email

	s.byID[user.ID] = user
	s.emailToID[email] = user.ID

	return nil
}

func (s *MemoryStore) GetByEmail(ctx context.Context, email string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	email = strings.ToLower(strings.TrimSpace(email))

	id, exists := s.emailToID[email]
	if !exists {
		return nil, autherrors.ErrUserNotFound
	}

	user := s.byID[id]
	return &user, nil
}

func (s *MemoryStore) GetByID(ctx context.Context, id string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.byID[id]
	if !exists {
		return nil, autherrors.ErrUserNotFound
	}

	return &user, nil
}
