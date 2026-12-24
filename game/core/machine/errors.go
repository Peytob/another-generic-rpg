package machine

import "errors"

var (
	ErrProgramNotFound = errors.New("scene shader program not found")
	ErrTextureNotFound = errors.New("scene texture not found")
)
