package retry

import (
	"math"
	"math/rand"
	"time"
)

func NewBackoff() *Backoff {
	bo := &Backoff{
		minDelay:      500 * time.Millisecond,
		maxDelay:      5 * time.Second,
		factor:        2,
		jitterPercent: 0.2,
	}
	bo.capAtAttempt = bo.computeCapAtAttempt()
	return bo
}

type Backoff struct {
	minDelay      time.Duration // Minimun delay allowed
	maxDelay      time.Duration // Maximum delay allowed
	factor        float64       // Multiplier for each attempt
	jitterPercent float64       // Max percentage of jitter to apply (e.g., 0.5 = 50%)
	capAtAttempt  int           // The attempt number at which delay reaches Max and no longer grows
}

func (b *Backoff) WithMinDelay(delay time.Duration) *Backoff {
	b.minDelay = delay
	b.capAtAttempt = b.computeCapAtAttempt()
	return b
}

func (b *Backoff) WithMaxDelay(delay time.Duration) *Backoff {
	b.maxDelay = delay
	b.capAtAttempt = b.computeCapAtAttempt()
	return b
}

func (b *Backoff) WithFactor(factor float64) *Backoff {
	b.factor = factor
	b.capAtAttempt = b.computeCapAtAttempt()
	return b
}

func (b *Backoff) WithJitterPercent(jitterPercent float64) *Backoff {
	b.jitterPercent = jitterPercent
	return b
}

// DurationForAttempt calculates the backoff duration based on the attempt number.
func (b *Backoff) DurationForAttempt(attempt int) time.Duration {
	var delay time.Duration
	if attempt < b.capAtAttempt {
		delay = b.minDelay * time.Duration(math.Pow(b.factor, float64(attempt)))
	} else {
		delay = b.maxDelay
	}

	// Apply jitter
	jitter := rand.Int63n(int64(float64(delay) * b.jitterPercent))
	delay -= time.Duration(jitter)

	if delay < b.minDelay {
		delay = b.minDelay
	}
	return delay
}

func (b *Backoff) computeCapAtAttempt() int {
	if b.factor <= 1 || b.minDelay == 0 {
		return 0
	}
	maxRatio := float64(b.maxDelay) / float64(b.minDelay)
	n := math.Log(maxRatio) / math.Log(b.factor)
	return int(math.Ceil(n))
}
