package guider

import (
	"errors"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Calibration struct {
	ID          string    `json:"id"`
	Revision    string    `json:"revision"`
	PixelScale  float64   `json:"pixel_scale"`
	Orientation float64   `json:"orientation"`
	CreatedAt   time.Time `json:"created_at"`
}

type CalibrationStore struct {
	mu      sync.RWMutex
	current Calibration
}

func NewCalibrationStore() *CalibrationStore {
	return &CalibrationStore{}
}

func (store *CalibrationStore) Update(pixelScale float64, orientation float64) (Calibration, error) {
	if pixelScale <= 0 || math.IsNaN(pixelScale) {
		return Calibration{}, errors.New("pixel scale must be positive")
	}
	calibration := Calibration{ID: uuid.NewString(), Revision: uuid.NewString(), PixelScale: pixelScale, Orientation: orientation, CreatedAt: time.Now().UTC()}
	store.mu.Lock()
	store.current = calibration
	store.mu.Unlock()
	return calibration, nil
}

func (store *CalibrationStore) Current() (Calibration, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.current, store.current.ID != ""
}

func (calibration Calibration) Convert(dx float64, dy float64) (float64, float64) {
	angle := calibration.Orientation * math.Pi / 180
	azimuth := (dx*math.Cos(angle) - dy*math.Sin(angle)) * calibration.PixelScale
	altitude := (dx*math.Sin(angle) + dy*math.Cos(angle)) * calibration.PixelScale
	return azimuth, altitude
}
