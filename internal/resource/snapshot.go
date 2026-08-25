package resource

import (
	"sort"
	"time"
)

type Snapshot struct {
	Owners     map[string]string `json:"owners"`
	Leases     []Lease           `json:"leases"`
	CapturedAt time.Time         `json:"captured_at"`
}

func (manager *Manager) Snapshot() Snapshot {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.releaseExpiredLocked(time.Now().UTC())
	owners := make(map[string]string, len(manager.owners))
	for name, owner := range manager.owners {
		owners[name] = owner
	}
	leases := make([]Lease, 0, len(manager.leases))
	for _, lease := range manager.leases {
		leases = append(leases, lease)
	}
	sort.Slice(leases, func(i int, j int) bool { return leases[i].Token < leases[j].Token })
	return Snapshot{Owners: owners, Leases: leases, CapturedAt: time.Now().UTC()}
}

func (snapshot Snapshot) ActiveOwners() []string {
	set := map[string]struct{}{}
	for _, owner := range snapshot.Owners {
		set[owner] = struct{}{}
	}
	owners := make([]string, 0, len(set))
	for owner := range set {
		owners = append(owners, owner)
	}
	sort.Strings(owners)
	return owners
}
