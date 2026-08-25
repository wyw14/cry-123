package weather

import (
	"sync"
	"time"

	"github.com/wyw14/cry-123/internal/model"
)

type Evaluator struct {
	mu       sync.RWMutex
	policy   Policy
	sampler  *Sampler
	last     model.WeatherEvidence
	dangerAt time.Time
}

func NewEvaluator(sampler *Sampler, policy Policy) *Evaluator {
	return &Evaluator{sampler: sampler, policy: policy}
}

func (evaluator *Evaluator) Evaluate() model.WeatherEvidence {
	evidence := evaluator.sampler.Evidence(evaluator.policy)
	evaluator.mu.Lock()
	evaluator.last = evidence
	if !evidence.Safe {
		evaluator.dangerAt = time.Now().UTC()
	}
	evaluator.mu.Unlock()
	return evidence
}

func (evaluator *Evaluator) Current() model.WeatherEvidence {
	evaluator.mu.RLock()
	defer evaluator.mu.RUnlock()
	return evaluator.last
}

func (evaluator *Evaluator) UpdatePolicy(policy Policy) {
	evaluator.mu.Lock()
	evaluator.policy = policy
	evaluator.mu.Unlock()
}

func (evaluator *Evaluator) DangerActive(now time.Time) bool {
	evaluator.mu.RLock()
	defer evaluator.mu.RUnlock()
	return !evaluator.last.Safe || evaluator.policy.Expired(evaluator.last.ObservedAt, now)
}

func (evaluator *Evaluator) DangerSince() time.Time {
	evaluator.mu.RLock()
	defer evaluator.mu.RUnlock()
	return evaluator.dangerAt
}
