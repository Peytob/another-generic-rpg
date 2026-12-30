package loop

import (
	"fmt"
	"time"
)

const DefaultMaxCatchUp = 5

type Fixed interface {
	Tick() time.Duration
	Remainder() time.Duration
	Accumulate(dt time.Duration) int
	Reset()
}

type fixed struct {
	tick       time.Duration
	maxCatchUp int
	acc        time.Duration
}

func NewFixed(tick time.Duration, opts ...Option) (Fixed, error) {
	o := newOptions(opts)
	if tick <= 0 {
		return nil, fmt.Errorf("%w: %s", ErrInvalidTick, tick)
	}

	if o.maxCatchUp <= 0 {
		return nil, fmt.Errorf("%w: %d", ErrInvalidMaxCatchUp, o.maxCatchUp)
	}

	return &fixed{
		tick:       tick,
		maxCatchUp: o.maxCatchUp,
	}, nil
}

func (f *fixed) Tick() time.Duration {
	return f.tick
}

func (f *fixed) Remainder() time.Duration {
	return f.acc
}

func (f *fixed) Accumulate(dt time.Duration) int {
	if dt <= 0 {
		return 0
	}

	f.acc += dt
	ticks := int(f.acc / f.tick)
	if ticks > f.maxCatchUp {
		f.acc = 0
		return f.maxCatchUp
	}

	f.acc -= time.Duration(ticks) * f.tick

	return ticks
}

func (f *fixed) Reset() {
	f.acc = 0
}
