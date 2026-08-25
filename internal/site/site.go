package site

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Site struct {
	mu        sync.RWMutex
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Elevation float64   `json:"elevation_m"`
	OpenedAt  time.Time `json:"opened_at"`
}

func New(name string, latitude float64, longitude float64, elevation float64) *Site {
	return &Site{
		ID:        uuid.NewString(),
		Name:      name,
		Latitude:  latitude,
		Longitude: longitude,
		Elevation: elevation,
		OpenedAt:  time.Now().UTC(),
	}
}

func (site *Site) Rename(name string) {
	site.mu.Lock()
	defer site.mu.Unlock()
	if name != "" {
		site.Name = name
	}
}

func (site *Site) Snapshot() Site {
	site.mu.RLock()
	defer site.mu.RUnlock()
	return Site{
		ID:        site.ID,
		Name:      site.Name,
		Latitude:  site.Latitude,
		Longitude: site.Longitude,
		Elevation: site.Elevation,
		OpenedAt:  site.OpenedAt,
	}
}

func (site *Site) LocalSiderealHour(at time.Time) float64 {
	seconds := float64(at.UTC().Unix()%86164) + site.Longitude*240
	for seconds < 0 {
		seconds += 86164
	}
	return seconds / 86164 * 24
}
