package dome

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type HomeReference struct {
	Revision  string    `json:"revision"`
	Offset    float64   `json:"offset"`
	CreatedAt time.Time `json:"created_at"`
}

type ReferenceStore struct {
	mu      sync.RWMutex
	current HomeReference
	history []HomeReference
}

func NewReferenceStore(offset float64) *ReferenceStore {
	reference := HomeReference{Revision: uuid.NewString(), Offset: offset, CreatedAt: time.Now().UTC()}
	return &ReferenceStore{current: reference, history: []HomeReference{reference}}
}

func (store *ReferenceStore) Rehome(offset float64) HomeReference {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.current = HomeReference{Revision: uuid.NewString(), Offset: offset, CreatedAt: time.Now().UTC()}
	store.history = append(store.history, store.current)
	return store.current
}

func (store *ReferenceStore) Current() HomeReference {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.current
}

func (store *ReferenceStore) Resolve(revision string) (HomeReference, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	for _, reference := range store.history {
		if reference.Revision == revision {
			return reference, nil
		}
	}
	return HomeReference{}, errors.New("dome home reference not found")
}

func (store *ReferenceStore) History() []HomeReference {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return append([]HomeReference(nil), store.history...)
}
