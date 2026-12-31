package loader

import (
	"context"
	"time"
)

type Worker interface {
	AppendJob(job Job)
	StartJobs(ctx context.Context, timeout time.Duration) error
	CommitJobs(ctx context.Context) error // вызвать с основного потока. Данные коммитятся синхронно
	Done() <-chan struct{}
}

type Job interface {
	Name() string
	Start(ctx context.Context) error
	Commit(ctx context.Context) error
	Done() <-chan struct{}
	Error() error
}

type LoadJobsProvider interface {
	Jobs() []Job
}
