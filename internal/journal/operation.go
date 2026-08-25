package journal

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Operation struct {
	ID        string    `json:"id"`
	Owner     string    `json:"owner"`
	Priority  int       `json:"priority"`
	Revision  string    `json:"revision"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}

type OperationLog struct {
	mu         sync.RWMutex
	operations []Operation
	current    Operation
}

func NewOperationLog() *OperationLog {
	return &OperationLog{}
}

func (log *OperationLog) Begin(owner string, priority int) Operation {
	log.mu.Lock()
	defer log.mu.Unlock()
	operation := Operation{ID: uuid.NewString(), Owner: owner, Priority: priority, Revision: uuid.NewString(), State: "active", CreatedAt: time.Now().UTC()}
	if log.current.ID == "" || priority >= log.current.Priority {
		if log.current.ID != "" {
			log.current.State = "superseded"
			log.operations = append(log.operations, log.current)
		}
		log.current = operation
	} else {
		operation.State = "rejected"
		log.operations = append(log.operations, operation)
	}
	return operation
}

func (log *OperationLog) Current() Operation {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return log.current
}

func (log *OperationLog) Valid(owner string, revision string) bool {
	current := log.Current()
	return current.Owner == owner && current.Revision == revision && current.State == "active"
}

func (log *OperationLog) History() []Operation {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return append([]Operation(nil), log.operations...)
}
