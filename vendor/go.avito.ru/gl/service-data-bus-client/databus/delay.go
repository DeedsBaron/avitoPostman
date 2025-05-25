package databus

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	DefaultInitialDelay        = 200 * time.Millisecond
	DefaultMaxDelay            = 60 * time.Second
	DefaultMultiplier          = 1.5
	DefaultRandomizationFactor = 0.5
)

var (
	rnd   = rand.New(rand.NewSource(time.Now().Unix()))
	rndMu sync.Mutex
)

type DelayFunc func(attempt uint) time.Duration

func ExponentialDelay(initialDelay, maxdelay time.Duration, multiplier, randomizationFactor float64) DelayFunc {
	randomInRange := func(left, right float64) time.Duration {
		rndMu.Lock()
		offset := rnd.Float64() * (right - left)
		rndMu.Unlock()

		return time.Duration(left + offset)
	}

	return func(attempt uint) time.Duration {
		delay := float64(initialDelay) * math.Pow(multiplier, float64(attempt))
		delta := delay * randomizationFactor

		minDelta, maxDelta := delay-delta, delay+delta

		randomizedDelay := randomInRange(minDelta, maxDelta)

		if randomizedDelay > 0 && randomizedDelay < maxdelay {
			return randomizedDelay
		}

		return maxdelay
	}
}
