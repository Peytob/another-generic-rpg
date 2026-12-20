package loader

import "context"

type job struct {
	name   string
	start  func(ctx context.Context) error
	commit func(ctx context.Context) error

	done chan struct{}
	err  error
}

func NewJob(name string, start, commit func(ctx context.Context) error) Job {
	return &job{
		name:   name,
		start:  start,
		commit: commit,
		done:   make(chan struct{}),
	}
}

func (j *job) Name() string {
	return j.name
}

func (j *job) Start(ctx context.Context) error {
	defer close(j.done)

	j.err = j.start(ctx)

	return j.err
}

func (j *job) Commit(ctx context.Context) error {
	j.err = j.commit(ctx)

	return j.err
}

func (j *job) Done() <-chan struct{} {
	return j.done
}

func (j *job) Error() error {
	return j.err
}
