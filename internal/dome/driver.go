package dome

import (
	"errors"
	"sync"
	"time"
)

type DriverResult struct {
	Position string `json:"position"`
	Latch    string `json:"latch"`
	Queued   bool   `json:"queued"`
}

type Driver struct {
	mu           sync.Mutex
	latchDelay   time.Duration
	confirmLatch bool
}

func NewDriver(latchDelay time.Duration) *Driver {
	return &Driver{latchDelay: latchDelay, confirmLatch: true}
}

func (driver *Driver) SetLatchConfirmation(enabled bool) {
	driver.mu.Lock()
	driver.confirmLatch = enabled
	driver.mu.Unlock()
}

func (driver *Driver) Close(timeout time.Duration) (DriverResult, error) {
	driver.mu.Lock()
	delay := driver.latchDelay
	confirm := driver.confirmLatch
	driver.mu.Unlock()
	if delay > timeout || !confirm {
		return DriverResult{Position: "closed", Latch: "unconfirmed", Queued: false}, errors.New("latch confirm timeout")
	}
	if delay > 0 {
		time.Sleep(delay)
	}
	return DriverResult{Position: "closed", Latch: "locked", Queued: false}, nil
}

func (driver *Driver) Open() DriverResult {
	return DriverResult{Position: "open", Latch: "released", Queued: false}
}
