package machine

import (
	"game/input"
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

type Frame struct {
	// Dt is the real duration of the current frame (already clamped).
	// During EachTick stages it is temporarily set to the fixed tick.
	Dt time.Duration

	// Input is the input snapshot drained by the input module
	Input input.Frame

	// Viewport is the size of the drawable area in pixels
	Viewport mgl32.Vec2
}
