package ephemeris

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-123/internal/model"
)

type ReferenceStore struct {
	mu        sync.RWMutex
	revision  string
	pointings map[string]model.Pointing
	ready     bool
}

func NewReferenceStore() *ReferenceStore {
	return &ReferenceStore{pointings: map[string]model.Pointing{}}
}

func (store *ReferenceStore) Restore(revision string, values map[string]model.Pointing) error {
	if revision == "" {
		return errors.New("coordinate reference revision is required")
	}
	copyValues := make(map[string]model.Pointing, len(values))
	for key, value := range values {
		copyValues[key] = value
	}
	store.mu.Lock()
	store.revision = revision
	store.pointings = copyValues
	store.ready = true
	store.mu.Unlock()
	return nil
}

func (store *ReferenceStore) Ready() bool {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.ready
}

func (store *ReferenceStore) Revision() string {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.revision
}

func (store *ReferenceStore) Values() map[string]model.Pointing {
	store.mu.RLock()
	defer store.mu.RUnlock()
	values := make(map[string]model.Pointing, len(store.pointings))
	for key, value := range store.pointings {
		values[key] = value
	}
	return values
}
