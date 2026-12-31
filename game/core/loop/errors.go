package loop

import "errors"

var (
	ErrInvalidTick       = errors.New("tick must be positive")
	ErrInvalidMaxDelta   = errors.New("max delta must be positive")
	ErrInvalidMaxCatchUp = errors.New("max catch-up must be positive")
)
