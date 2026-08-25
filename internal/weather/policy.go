package weather

import (
	"time"

	"github.com/google/uuid"
)

type Policy struct {
	Revision    string        `json:"revision"`
	MaxWindMPS  float64       `json:"max_wind_mps"`
	MaxHumidity float64       `json:"max_humidity"`
	ValidFor    time.Duration `json:"valid_for"`
}

func DefaultPolicy() Policy {
	return Policy{Revision: uuid.NewString(), MaxWindMPS: 15, MaxHumidity: 92, ValidFor: 45 * time.Second}
}

func (policy Policy) Allows(sample Sample) bool {
	return !sample.Rain && sample.WindMPS <= policy.MaxWindMPS && sample.Humidity <= policy.MaxHumidity
}

func (policy Policy) Replace(maxWind float64, maxHumidity float64, validFor time.Duration) Policy {
	if maxWind <= 0 {
		maxWind = policy.MaxWindMPS
	}
	if maxHumidity <= 0 {
		maxHumidity = policy.MaxHumidity
	}
	if validFor <= 0 {
		validFor = policy.ValidFor
	}
	return Policy{Revision: uuid.NewString(), MaxWindMPS: maxWind, MaxHumidity: maxHumidity, ValidFor: validFor}
}

func (policy Policy) Expired(evidenceTime time.Time, now time.Time) bool {
	return now.After(evidenceTime.Add(policy.ValidFor))
}
