package world

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"game/gameplay/protocol"
	"game/gameplay/tilemap"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	playerSpeed = 256.0
	playerStep  = playerSpeed * float32(protocol.Tick) / float32(time.Second)
)

type World struct {
	tilemap  *tilemap.Tilemap
	entities []*entity
	tick     uint64
}

type entity struct {
	id       protocol.EntityID
	position mgl32.Vec2
}

func NewWorld(tilemap *tilemap.Tilemap) *World {
	return &World{tilemap: tilemap}
}

func (w *World) Spawn(id protocol.EntityID, position mgl32.Vec2) error {
	i, exists := slices.BinarySearchFunc(w.entities, id, compareEntity)
	if exists {
		return fmt.Errorf("%w: %d", ErrEntityAlreadyExists, id)
	}

	w.entities = slices.Insert(w.entities, i, &entity{id: id, position: position})

	return nil
}

func (w *World) Step(id protocol.EntityID, command protocol.Command) protocol.Snapshot {
	if e, ok := w.entity(id); ok {
		e.position = e.position.Add(command.Move.Mul(playerStep))
	}
	w.tick++

	return w.snapshot()
}

func (w *World) entity(id protocol.EntityID) (*entity, bool) {
	i, found := slices.BinarySearchFunc(w.entities, id, compareEntity)
	if !found {
		return nil, false
	}

	return w.entities[i], true
}

func (w *World) snapshot() protocol.Snapshot {
	entities := make([]protocol.EntityState, 0, len(w.entities))
	for _, e := range w.entities {
		entities = append(entities, protocol.EntityState{ID: e.id, Position: e.position})
	}

	return protocol.Snapshot{Tick: w.tick, Entities: entities}
}

func compareEntity(e *entity, id protocol.EntityID) int {
	return cmp.Compare(e.id, id)
}
