package loader

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type worker struct {
	jobs []Job

	done     chan struct{}
	finish   sync.Once
	timedOut bool

	started   bool
	committed bool
}

func NewWorker() Worker {
	return &worker{
		done: make(chan struct{}),
	}
}

func (w *worker) AppendJob(job Job) {
	w.jobs = append(w.jobs, job)
}

func (w *worker) StartJobs(ctx context.Context, timeout time.Duration) error {
	if len(w.jobs) == 0 {
		return ErrNoJobs
	}

	if w.started {
		return ErrAlreadyStarted
	}
	w.started = true

	var timer *time.Timer
	if timeout > 0 {
		timer = time.AfterFunc(timeout, w.expire)
	}

	var wg sync.WaitGroup
	for _, job := range w.jobs {
		wg.Go(func() {
			_ = job.Start(ctx)
		})
	}

	go func() {
		wg.Wait()

		if timer != nil {
			timer.Stop()
		}

		w.complete()
	}()

	return nil
}

func (w *worker) CommitJobs(ctx context.Context) error {
	if !w.started {
		return ErrNotStarted
	}

	if w.committed {
		return ErrAlreadyCommitted
	}

	select {
	case <-w.done:
	default:
		return ErrNotFinished
	}
	w.committed = true

	var joinedErr error
	if w.timedOut {
		joinedErr = errors.Join(joinedErr, ErrTimeout)
	}

	for _, job := range w.jobs {
		joinedErr = errors.Join(joinedErr, w.commit(ctx, job))
	}

	return joinedErr
}

func (w *worker) Done() <-chan struct{} {
	return w.done
}

func (w *worker) commit(ctx context.Context, job Job) error {
	select {
	case <-job.Done():
	default:
		return nil
	}

	if err := job.Error(); err != nil {
		return fmt.Errorf("%s: %w", job.Name(), err)
	}

	if err := job.Commit(ctx); err != nil {
		return fmt.Errorf("%s: %w", job.Name(), err)
	}

	return nil
}

func (w *worker) complete() {
	w.finish.Do(func() {
		close(w.done)
	})
}

func (w *worker) expire() {
	w.finish.Do(func() {
		w.timedOut = true
		close(w.done)
	})
}
