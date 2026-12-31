package loop

import (
	"context"
	"fmt"
	"time"
)

type Step func(ctx context.Context) error

func RunFixed(ctx context.Context, fixed Fixed, step Step) error {
	var (
		last = time.Now()
		tick int
	)

	for ctx.Err() == nil {
		now := time.Now()
		due := fixed.Accumulate(now.Sub(last))
		last = now

		for range due {
			tick++
			if err := step(ctx); err != nil {
				return fmt.Errorf("tick %d: %w", tick, err)
			}
		}

		if !sleep(ctx, fixed.Tick()-fixed.Remainder()-time.Since(now)) {
			break
		}
	}

	return nil
}

func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
