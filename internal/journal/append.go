package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-123/internal/model"
)

type Store struct {
	mu     sync.Mutex
	path   string
	events []model.Event
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("journal path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	store := &Store{path: path}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (store *Store) load() error {
	file, err := os.Open(store.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		store.events = append(store.events, event)
	}
	return scanner.Err()
}

func (store *Store) Append(event model.Event) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	file, err := os.OpenFile(store.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	err = encoder.Encode(event)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	store.events = append(store.events, event)
	return nil
}

func (store *Store) Events() []model.Event {
	store.mu.Lock()
	defer store.mu.Unlock()
	return append([]model.Event(nil), store.events...)
}

func (store *Store) Path() string {
	return store.path
}
