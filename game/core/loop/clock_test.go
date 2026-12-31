package loop

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

const (
	frameDelta  = 16 * time.Millisecond
	doubleFrame = 2 * frameDelta
	longStall   = time.Hour
)

func TestFrameClockFirstDeltaIsZero(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		clock, err := NewFrameClock()
		if err != nil {
			t.Fatalf("new frame clock: %v", err)
		}

		time.Sleep(frameDelta)

		if got := clock.Delta(); got != 0 {
			t.Fatalf("first delta = %s, want 0", got)
		}
	})
}

func TestFrameClockMeasuresDelta(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		clock, err := NewFrameClock()
		if err != nil {
			t.Fatalf("new frame clock: %v", err)
		}

		clock.Delta()
		time.Sleep(frameDelta)

		if got := clock.Delta(); got != frameDelta {
			t.Fatalf("delta = %s, want %s", got, frameDelta)
		}

		time.Sleep(doubleFrame)

		if got := clock.Delta(); got != doubleFrame {
			t.Fatalf("second delta = %s, want %s", got, doubleFrame)
		}
	})
}

func TestFrameClockClampsLargeDelta(t *testing.T) {
	const maxDelta = 250 * time.Millisecond

	synctest.Test(t, func(t *testing.T) {
		clock, err := NewFrameClock(WithMaxDelta(maxDelta))
		if err != nil {
			t.Fatalf("new frame clock: %v", err)
		}

		clock.Delta()
		time.Sleep(longStall)

		if got := clock.Delta(); got != maxDelta {
			t.Fatalf("clamped delta = %s, want %s", got, maxDelta)
		}

		time.Sleep(frameDelta)

		if got := clock.Delta(); got != frameDelta {
			t.Fatalf("delta after clamp = %s, want %s", got, frameDelta)
		}
	})
}

func TestFrameClockDefaultMaxDelta(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		clock, err := NewFrameClock()
		if err != nil {
			t.Fatalf("new frame clock: %v", err)
		}

		clock.Delta()
		time.Sleep(longStall)

		if got := clock.Delta(); got != DefaultMaxDelta {
			t.Fatalf("clamped delta = %s, want %s", got, DefaultMaxDelta)
		}
	})
}

func TestNewFrameClockValidatesMaxDelta(t *testing.T) {
	if _, err := NewFrameClock(WithMaxDelta(0)); !errors.Is(err, ErrInvalidMaxDelta) {
		t.Fatalf("err = %v, want %v", err, ErrInvalidMaxDelta)
	}
}
