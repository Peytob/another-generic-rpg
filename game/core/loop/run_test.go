package loop

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

const (
	runPeriods  = 5
	cancelDelay = runPeriods*tickDuration + halfTick

	failingTick = 3

	stalledTick = 1
	stall       = 20 * tickDuration
	tailTicks   = 2

	stallCancelDelay = tickDuration + stall + tailTicks*tickDuration + halfTick
)

var errStep = errors.New("step failed")

func TestRunFixedTicksPerPeriods(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		go cancelAfter(cancelDelay, cancel)

		fixed, err := NewFixed(tickDuration)
		if err != nil {
			t.Fatalf("new fixed: %v", err)
		}

		var (
			start = time.Now()
			ticks int
		)

		err = RunFixed(ctx, fixed, func(context.Context) error {
			ticks++
			return nil
		})

		if err != nil {
			t.Fatalf("run fixed: %v", err)
		}

		if ticks != runPeriods {
			t.Fatalf("ticks = %d, want %d", ticks, runPeriods)
		}

		if got := time.Since(start); got != cancelDelay {
			t.Fatalf("stopped after %s, want %s", got, cancelDelay)
		}
	})
}

func TestRunFixedStopsOnCancelledContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		fixed, err := NewFixed(tickDuration)
		if err != nil {
			t.Fatalf("new fixed: %v", err)
		}

		var ticks int

		err = RunFixed(ctx, fixed, func(context.Context) error {
			ticks++
			return nil
		})

		if err != nil {
			t.Fatalf("run fixed: %v", err)
		}

		if ticks != 0 {
			t.Fatalf("ticks = %d, want 0", ticks)
		}
	})
}

func TestRunFixedReturnsStepError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixed, err := NewFixed(tickDuration)
		if err != nil {
			t.Fatalf("new fixed: %v", err)
		}

		var calls int

		err = RunFixed(t.Context(), fixed, func(context.Context) error {
			calls++
			if calls == failingTick {
				return errStep
			}

			return nil
		})

		if !errors.Is(err, errStep) {
			t.Fatalf("err = %v, want %v", err, errStep)
		}

		if calls != failingTick {
			t.Fatalf("steps = %d, want %d", calls, failingTick)
		}
	})
}

func TestRunFixedBoundsCatchUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		go cancelAfter(stallCancelDelay, cancel)

		fixed, err := NewFixed(tickDuration)
		if err != nil {
			t.Fatalf("new fixed: %v", err)
		}

		var ticks int

		err = RunFixed(ctx, fixed, func(context.Context) error {
			ticks++
			if ticks == stalledTick {
				time.Sleep(stall)
			}

			return nil
		})

		if err != nil {
			t.Fatalf("run fixed: %v", err)
		}

		want := stalledTick + DefaultMaxCatchUp + tailTicks
		if ticks != want {
			t.Fatalf("ticks = %d, want %d", ticks, want)
		}
	})
}

func cancelAfter(d time.Duration, cancel context.CancelFunc) {
	time.Sleep(d)
	cancel()
}
