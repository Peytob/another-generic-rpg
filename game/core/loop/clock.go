package loop

import (
	"fmt"
	"time"
)

const DefaultMaxDelta = 100 * time.Millisecond

type FrameClock interface {
	Delta() time.Duration
}

type frameClock struct {
	maxDelta time.Duration
	last     time.Time
}

func NewFrameClock(opts ...Option) (FrameClock, error) {
	o := newOptions(opts)
	if o.maxDelta <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrInvalidMaxDelta, o.maxDelta)
	}

	return &frameClock{maxDelta: o.maxDelta}, nil
}

func (c *frameClock) Delta() time.Duration {
	now := time.Now()
	if c.last.IsZero() {
		c.last = now
		return 0
	}

	delta := now.Sub(c.last)
	c.last = now

	return min(max(delta, 0), c.maxDelta)
}
