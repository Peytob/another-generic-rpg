package loop

import (
	"errors"
	"testing"
	"time"
)

const (
	tickDuration = 50 * time.Millisecond
	halfTick     = tickDuration / 2
	nanosecond   = time.Nanosecond

	shortFrame = 30 * time.Millisecond
	midFrame   = 40 * time.Millisecond
	longFrame  = 70 * time.Millisecond

	unevenPeriods = 4
	extraTicks    = 2
	atLimit       = 1
)

func TestFixedTicksPerPeriods(t *testing.T) {
	fixed, err := NewFixed(tickDuration)
	if err != nil {
		t.Fatalf("new fixed: %v", err)
	}

	t.Run("uneven frames", func(t *testing.T) {
		frames := []time.Duration{shortFrame, shortFrame, midFrame, longFrame, shortFrame}

		var total int
		for _, frame := range frames {
			total += fixed.Accumulate(frame)
		}

		if total != unevenPeriods {
			t.Fatalf("ticks = %d, want %d", total, unevenPeriods)
		}

		if got := fixed.Remainder(); got != 0 {
			t.Fatalf("remainder = %s, want 0", got)
		}
	})

	t.Run("single advance", func(t *testing.T) {
		if got := fixed.Accumulate(unevenPeriods * tickDuration); got != unevenPeriods {
			t.Fatalf("ticks = %d, want %d", got, unevenPeriods)
		}

		if got := fixed.Remainder(); got != 0 {
			t.Fatalf("remainder = %s, want 0", got)
		}
	})
}

func TestFixedCatchUpLimitResetsRemainder(t *testing.T) {
	fixed, err := NewFixed(tickDuration)
	if err != nil {
		t.Fatalf("new fixed: %v", err)
	}

	backlog := (DefaultMaxCatchUp+extraTicks)*tickDuration + halfTick

	if got := fixed.Accumulate(backlog); got != DefaultMaxCatchUp {
		t.Fatalf("ticks = %d, want %d", got, DefaultMaxCatchUp)
	}

	if got := fixed.Accumulate(tickDuration - nanosecond); got != 0 {
		t.Fatalf("ticks after backlog = %d, want 0", got)
	}

	if got := fixed.Accumulate(nanosecond); got != 1 {
		t.Fatalf("ticks at period boundary = %d, want 1", got)
	}

	if got := fixed.Remainder(); got != 0 {
		t.Fatalf("remainder = %s, want 0", got)
	}
}

func TestFixedKeepsRemainderAtLimit(t *testing.T) {
	fixed, err := NewFixed(tickDuration, WithMaxCatchUp(atLimit))
	if err != nil {
		t.Fatalf("new fixed: %v", err)
	}

	if got := fixed.Accumulate(tickDuration + halfTick); got != atLimit {
		t.Fatalf("ticks = %d, want %d", got, atLimit)
	}

	if got := fixed.Remainder(); got != halfTick {
		t.Fatalf("remainder = %s, want %s", got, halfTick)
	}
}

func TestFixedIgnoresNonPositiveDelta(t *testing.T) {
	fixed, err := NewFixed(tickDuration)
	if err != nil {
		t.Fatalf("new fixed: %v", err)
	}

	fixed.Accumulate(halfTick)

	if got := fixed.Accumulate(0); got != 0 {
		t.Fatalf("ticks for zero delta = %d, want 0", got)
	}

	if got := fixed.Accumulate(-tickDuration); got != 0 {
		t.Fatalf("ticks for negative delta = %d, want 0", got)
	}

	if got := fixed.Remainder(); got != halfTick {
		t.Fatalf("remainder = %s, want %s", got, halfTick)
	}
}

func TestFixedResetClearsRemainder(t *testing.T) {
	fixed, err := NewFixed(tickDuration)
	if err != nil {
		t.Fatalf("new fixed: %v", err)
	}

	fixed.Accumulate(halfTick)
	fixed.Reset()

	if got := fixed.Remainder(); got != 0 {
		t.Fatalf("remainder after reset = %s, want 0", got)
	}

	if got := fixed.Accumulate(halfTick); got != 0 {
		t.Fatalf("ticks after reset = %d, want 0", got)
	}
}

func TestNewFixedValidates(t *testing.T) {
	tests := []struct {
		name string
		tick time.Duration
		opts []Option
		want error
	}{
		{name: "zero tick", tick: 0, want: ErrInvalidTick},
		{name: "negative tick", tick: -tickDuration, want: ErrInvalidTick},
		{name: "zero max catch-up", tick: tickDuration, opts: []Option{WithMaxCatchUp(0)}, want: ErrInvalidMaxCatchUp},
		{name: "valid", tick: tickDuration, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewFixed(tt.tick, tt.opts...)

			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}
