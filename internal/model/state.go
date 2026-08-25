package model

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type RevisionClock struct {
	mu      sync.Mutex
	prefix  string
	version int64
}

func NewRevisionClock(prefix string) *RevisionClock {
	return &RevisionClock{prefix: prefix}
}

func (clock *RevisionClock) Next() string {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	clock.version++
	return fmt.Sprintf("%s-%06d-%s", clock.prefix, clock.version, uuid.NewString())
}

func NewEvent(kind string, revision string, data map[string]any) Event {
	return Event{
		ID:        uuid.NewString(),
		Kind:      kind,
		Revision:  revision,
		Timestamp: time.Now().UTC(),
		Data:      CopyMap(data),
	}
}

func NewOperation(state string, revision string, message string) OperationResult {
	return OperationResult{
		OperationID: uuid.NewString(),
		State:       state,
		Revision:    revision,
		Message:     message,
	}
}

func CopyMap(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}
