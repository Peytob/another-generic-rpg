package loop

import "time"

type Option func(*options)

type options struct {
	maxDelta   time.Duration
	maxCatchUp int
}

func WithMaxDelta(d time.Duration) Option {
	return func(o *options) {
		o.maxDelta = d
	}
}

func WithMaxCatchUp(ticks int) Option {
	return func(o *options) {
		o.maxCatchUp = ticks
	}
}

func newOptions(opts []Option) options {
	o := options{
		maxDelta:   DefaultMaxDelta,
		maxCatchUp: DefaultMaxCatchUp,
	}
	for _, opt := range opts {
		opt(&o)
	}

	return o
}
