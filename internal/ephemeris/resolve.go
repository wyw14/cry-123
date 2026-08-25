package ephemeris

import (
	"errors"
	"hash/fnv"
	"math"
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type Target struct {
	Name      string  `json:"name"`
	RightAsc  float64 `json:"right_ascension"`
	Decline   float64 `json:"declination"`
	FastMover bool    `json:"fast_mover"`
}

type Resolver struct {
	mu       sync.RWMutex
	clock    *model.RevisionClock
	resolved map[string]model.Pointing
}

func NewResolver() *Resolver {
	return &Resolver{clock: model.NewRevisionClock("coordinate"), resolved: map[string]model.Pointing{}}
}

func (resolver *Resolver) Resolve(target Target, instant Instant, siderealHour float64) (model.Pointing, error) {
	if target.Name == "" {
		return model.Pointing{}, errors.New("target name is required")
	}
	hourAngle := siderealHour*15 - target.RightAsc
	azimuth := model.NormalizeDegrees(hourAngle + 180)
	altitude := model.Clamp(90-math.Abs(target.Decline-hourAngle/8), 5, 88)
	if target.FastMover {
		azimuth = model.NormalizeDegrees(azimuth + float64(instant.TAINanos%1_000_000_000)/1_000_000_000)
	}
	pointing := model.Pointing{Azimuth: azimuth, Altitude: altitude, Revision: resolver.clock.Next()}
	resolver.mu.Lock()
	resolver.resolved[target.Name] = pointing
	resolver.mu.Unlock()
	return pointing, nil
}

func (resolver *Resolver) Last(name string) (model.Pointing, bool) {
	resolver.mu.RLock()
	defer resolver.mu.RUnlock()
	pointing, ok := resolver.resolved[name]
	return pointing, ok
}

func (resolver *Resolver) CatalogID(target Target) uint64 {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(target.Name))
	return hash.Sum64()
}

func (resolver *Resolver) ResolveUTC(target Target, at time.Time, siderealHour float64) (model.Pointing, error) {
	return resolver.Resolve(target, FromUTC(at), siderealHour)
}
