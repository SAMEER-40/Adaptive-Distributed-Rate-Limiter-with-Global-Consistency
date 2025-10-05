package engine

import (
	"sync"
)

// EWMA implements an Exponential Weighted Moving Average.
// It is used to smooth out noisy metrics like request rates or latencies.
type EWMA struct {
	alpha float64 // Decay factor (0 < alpha < 1)
	value float64 // Current smoothed value
	init  bool    // Whether the first value has been added
	mu    sync.RWMutex
}

// NewEWMA creates a new EWMA tracker.
// alpha represents the weight given to the most recent observation.
// Higher alpha = more responsive, Lower alpha = smoother.
func NewEWMA(alpha float64) *EWMA {
	return &EWMA{
		alpha: alpha,
	}
}

// Add updates the moving average with a new observation.
func (e *EWMA) Add(n float64) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.init {
		e.value = n
		e.init = true
		return
	}

	// EWMA formula: St = alpha * Xt + (1 - alpha) * St-1
	e.value = e.alpha*n + (1-e.alpha)*e.value
}

// Value returns the current smoothed value.
func (e *EWMA) Value() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.value
}
