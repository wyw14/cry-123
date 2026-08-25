package weather

import (
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type Sample struct {
	WindMPS  float64   `json:"wind_mps"`
	Rain     bool      `json:"rain"`
	Humidity float64   `json:"humidity"`
	Observed time.Time `json:"observed"`
}

type Sampler struct {
	mu      sync.RWMutex
	epoch   int64
	samples []Sample
}

func NewSampler() *Sampler {
	return &Sampler{}
}

func (sampler *Sampler) Add(sample Sample) int64 {
	if sample.Observed.IsZero() {
		sample.Observed = time.Now().UTC()
	}
	sampler.mu.Lock()
	sampler.epoch++
	sampler.samples = append(sampler.samples, sample)
	epoch := sampler.epoch
	sampler.mu.Unlock()
	return epoch
}

func (sampler *Sampler) Latest() (Sample, int64, bool) {
	sampler.mu.RLock()
	defer sampler.mu.RUnlock()
	if len(sampler.samples) == 0 {
		return Sample{}, sampler.epoch, false
	}
	return sampler.samples[len(sampler.samples)-1], sampler.epoch, true
}

func (sampler *Sampler) Evidence(policy Policy) model.WeatherEvidence {
	sample, epoch, ok := sampler.Latest()
	if !ok {
		return model.WeatherEvidence{Epoch: epoch, Safe: false, Policy: policy.Revision}
	}
	safe := policy.Allows(sample)
	return model.WeatherEvidence{Epoch: epoch, WindMPS: sample.WindMPS, Rain: sample.Rain, Humidity: sample.Humidity, Safe: safe, Policy: policy.Revision, ObservedAt: sample.Observed, ValidThrough: sample.Observed.Add(policy.ValidFor)}
}
