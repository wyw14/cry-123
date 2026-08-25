package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type Snapshot struct {
	ID        string         `json:"id"`
	Revision  string         `json:"revision"`
	CreatedAt time.Time      `json:"created_at"`
	Values    map[string]any `json:"values"`
}

func WriteSnapshot(path string, revision string, values map[string]any) (Snapshot, error) {
	if revision == "" {
		return Snapshot{}, errors.New("snapshot revision is required")
	}
	snapshot := Snapshot{ID: uuid.NewString(), Revision: revision, CreatedAt: time.Now().UTC(), Values: values}
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return Snapshot{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Snapshot{}, err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func ReadSnapshot(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	if snapshot.Revision == "" {
		return Snapshot{}, errors.New("snapshot revision is missing")
	}
	return snapshot, nil
}

func (snapshot Snapshot) Value(key string) (any, bool) {
	value, ok := snapshot.Values[key]
	return value, ok
}
