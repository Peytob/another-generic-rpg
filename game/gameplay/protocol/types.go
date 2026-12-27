package protocol

import (
	"time"

	"github.com/go-gl/mathgl/mgl32"
)

const Tick = time.Second / 60

type EntityID uint64

type Command struct {
	Sequence uint32
	Move     mgl32.Vec2
}

type EntityState struct {
	ID       EntityID
	Position mgl32.Vec2
}

type Snapshot struct {
	Tick     uint64
	Entities []EntityState
}
