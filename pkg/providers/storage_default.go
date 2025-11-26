package providers

import (
	"fmt"
	"sync"

	"github.com/dotflow-io/dotflow-go/pkg/abc"
	"github.com/dotflow-io/dotflow-go/pkg/context"
)

// StorageDefault is the default in-memory storage implementation
type StorageDefault struct {
	mu    sync.RWMutex
	store map[string]*context.Context
}

// NewStorageDefault creates a new default storage instance
func NewStorageDefault() abc.Storage {
	return &StorageDefault{
		store: make(map[string]*context.Context),
	}
}

// Post stores a context with the given key
func (s *StorageDefault) Post(key string, ctx *context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[key] = ctx
	return nil
}

// Get retrieves a context by key
func (s *StorageDefault) Get(key string) (*context.Context, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ctx, ok := s.store[key]; ok {
		return ctx, nil
	}
	return context.NewEmptyContext(nil), nil
}

// Key generates a storage key for a task
func (s *StorageDefault) Key(task interface{}) string {
	return fmt.Sprintf("%p", task)
}

