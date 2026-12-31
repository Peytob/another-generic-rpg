package loader

import "errors"

var (
	ErrNoJobs           = errors.New("no jobs to start")
	ErrAlreadyStarted   = errors.New("jobs already started")
	ErrNotStarted       = errors.New("jobs not started")
	ErrNotFinished      = errors.New("jobs not finished")
	ErrAlreadyCommitted = errors.New("jobs already committed")
	ErrTimeout          = errors.New("jobs loading timeout")
)
