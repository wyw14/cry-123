package mount

import (
	"errors"
	"sync"
)

type Reference struct {
	Revision      string  `json:"revision"`
	AzimuthOffset float64 `json:"azimuth_offset"`
	AltitudeZero  float64 `json:"altitude_zero"`
}

type ReferenceManager struct {
	mu        sync.RWMutex
	reference Reference
	ready     bool
}

func NewReferenceManager() *ReferenceManager {
	return &ReferenceManager{}
}

func (manager *ReferenceManager) Restore(reference Reference) error {
	if reference.Revision == "" {
		return errors.New("mount reference revision is required")
	}
	manager.mu.Lock()
	manager.reference = reference
	manager.ready = true
	manager.mu.Unlock()
	return nil
}

func (manager *ReferenceManager) Ready() bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.ready
}

func (manager *ReferenceManager) Current() Reference {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.reference
}

func (manager *ReferenceManager) Apply(rawAzimuth float64, rawAltitude float64) (float64, float64, error) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	if !manager.ready {
		return 0, 0, errors.New("mount reference not restored")
	}
	return modelNormalize(rawAzimuth + manager.reference.AzimuthOffset), rawAltitude + manager.reference.AltitudeZero, nil
}
