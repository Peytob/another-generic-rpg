package client

import "errors"

var (
	ErrWindowConfigIsNil  = errors.New("window configuration is nil")
	ErrUnexpectedBackend  = errors.New("unexpected gui backend")
	ErrUnsupportedContext = errors.New("unsupported OpenGL context")
)
