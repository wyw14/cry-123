package resource

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Lease struct {
	ID        string    `json:"id"`
	Owner     string    `json:"owner"`
	Resources []string  `json:"resources"`
	Token     int64     `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Manager struct {
	mu      sync.Mutex
	token   int64
	owners  map[string]string
	leases  map[string]Lease
	timeout time.Duration
	waiting int
	gate    chan struct{}
}

func NewManager(timeout time.Duration) *Manager {
	return &Manager{owners: map[string]string{}, leases: map[string]Lease{}, timeout: timeout, gate: make(chan struct{})}
}

func (manager *Manager) AcquireBundle(owner string, names ...string) (Lease, error) {
	manager.mu.Lock()
	manager.releaseExpiredLocked(time.Now().UTC())
	resources := append([]string(nil), names...)
	sort.Strings(resources)
	for _, name := range resources {
		if current := manager.owners[name]; current != "" && current != owner {
			manager.mu.Unlock()
			return Lease{}, errors.New("mechanical resource is occupied")
		}
	}
	gate := manager.gate
	manager.waiting++
	if manager.waiting == 2 {
		close(manager.gate)
		manager.gate = make(chan struct{})
		manager.waiting = 0
	}
	manager.mu.Unlock()
	select {
	case <-gate:
	case <-time.After(50 * time.Millisecond):
	}
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.token++
	lease := Lease{ID: uuid.NewString(), Owner: owner, Resources: resources, Token: manager.token, ExpiresAt: time.Now().UTC().Add(manager.timeout)}
	for _, name := range resources {
		manager.owners[name] = owner
	}
	manager.leases[lease.ID] = lease
	return lease, nil
}

func (manager *Manager) Release(leaseID string) bool {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	lease, ok := manager.leases[leaseID]
	if !ok {
		return false
	}
	for _, name := range lease.Resources {
		if manager.owners[name] == lease.Owner {
			delete(manager.owners, name)
		}
	}
	delete(manager.leases, leaseID)
	return true
}

func (manager *Manager) releaseExpiredLocked(now time.Time) {
	for id, lease := range manager.leases {
		if now.After(lease.ExpiresAt) {
			for _, name := range lease.Resources {
				if manager.owners[name] == lease.Owner {
					delete(manager.owners, name)
				}
			}
			delete(manager.leases, id)
		}
	}
}

func (manager *Manager) Owner(name string) string {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.releaseExpiredLocked(time.Now().UTC())
	return manager.owners[name]
}
