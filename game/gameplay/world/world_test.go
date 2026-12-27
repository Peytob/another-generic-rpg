package world

import (
	"errors"
	"math"
	"testing"

	"game/gameplay/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	steps   = 60
	epsilon = 1e-3

	player = protocol.EntityID(1)
	other  = protocol.EntityID(2)
)

func TestWorldStep(t *testing.T) {
	right, up := mgl32.Vec2{1, 0}, mgl32.Vec2{0, -1}

	t.Run("moves only the targeted entity", func(t *testing.T) {
		w := newTestWorld(t)
		snapshot := w.Step(player, protocol.Command{Move: right})

		if snapshot.Tick != 1 {
			t.Fatalf("tick = %d, want 1", snapshot.Tick)
		}

		assertPosition(t, entityPosition(t, snapshot, player), mgl32.Vec2{playerStep, 0})
		assertPosition(t, entityPosition(t, snapshot, other), mgl32.Vec2{5, 5})
	})

	t.Run("accumulates movement over steps", func(t *testing.T) {
		w := newTestWorld(t)

		var snapshot protocol.Snapshot
		for range steps {
			snapshot = w.Step(player, protocol.Command{Move: up})
		}

		if snapshot.Tick != steps {
			t.Fatalf("tick = %d, want %d", snapshot.Tick, steps)
		}

		assertPosition(t, entityPosition(t, snapshot, player), mgl32.Vec2{0, -steps * playerStep})
	})

	t.Run("keeps position on zero move", func(t *testing.T) {
		w := newTestWorld(t)
		snapshot := w.Step(player, protocol.Command{})

		assertPosition(t, entityPosition(t, snapshot, player), mgl32.Vec2{})
	})

	t.Run("moves diagonally at the same speed", func(t *testing.T) {
		w := newTestWorld(t)
		snapshot := w.Step(player, protocol.Command{Move: mgl32.Vec2{1, 1}.Normalize()})

		if got := entityPosition(t, snapshot, player).Len(); math.Abs(float64(got-playerStep)) > epsilon {
			t.Fatalf("travelled distance = %f, want %f", got, playerStep)
		}
	})

	t.Run("ignores unknown entity", func(t *testing.T) {
		w := newTestWorld(t)
		snapshot := w.Step(protocol.EntityID(42), protocol.Command{Move: right})

		if snapshot.Tick != 1 {
			t.Fatalf("tick = %d, want 1", snapshot.Tick)
		}

		assertPosition(t, entityPosition(t, snapshot, player), mgl32.Vec2{})
	})
}

func TestWorldStepDeterministic(t *testing.T) {
	right, up := mgl32.Vec2{1, 0}, mgl32.Vec2{0, -1}

	commands := []protocol.Command{
		{Sequence: 1, Move: right},
		{Sequence: 2, Move: right},
		{Sequence: 3, Move: mgl32.Vec2{1, 1}.Normalize()},
		{Sequence: 4, Move: up},
		{Sequence: 5},
		{Sequence: 6, Move: up},
		{Sequence: 7, Move: mgl32.Vec2{-1, 1}.Normalize()},
	}

	first, second := newTestWorld(t), newTestWorld(t)
	for _, command := range commands {
		a, b := first.Step(player, command), second.Step(player, command)
		if a.Tick != b.Tick || len(a.Entities) != len(b.Entities) {
			t.Fatalf("snapshots diverged on tick %d", command.Sequence)
		}

		for i := range a.Entities {
			if a.Entities[i] != b.Entities[i] {
				t.Fatalf("entity %d: %v != %v", a.Entities[i].ID, a.Entities[i], b.Entities[i])
			}
		}
	}
}

func TestWorldSnapshotOrderedByID(t *testing.T) {
	w := newTestWorld(t)

	if err := w.Spawn(3, mgl32.Vec2{}); err != nil {
		t.Fatalf("spawn: %v", err)
	}

	snapshot := w.Step(player, protocol.Command{})

	want := []protocol.EntityID{player, other, 3}
	if len(snapshot.Entities) != len(want) {
		t.Fatalf("entities count = %d, want %d", len(snapshot.Entities), len(want))
	}

	for i, id := range want {
		if snapshot.Entities[i].ID != id {
			t.Fatalf("entity %d id = %d, want %d", i, snapshot.Entities[i].ID, id)
		}
	}
}

func TestWorldSpawnRejectsDuplicate(t *testing.T) {
	w := newTestWorld(t)

	if err := w.Spawn(player, mgl32.Vec2{}); !errors.Is(err, ErrEntityAlreadyExists) {
		t.Fatalf("err = %v, want %v", err, ErrEntityAlreadyExists)
	}
}

func newTestWorld(t *testing.T) *World {
	t.Helper()

	w := NewWorld(nil)
	for _, e := range []struct {
		id       protocol.EntityID
		position mgl32.Vec2
	}{
		{id: other, position: mgl32.Vec2{5, 5}},
		{id: player},
	} {
		if err := w.Spawn(e.id, e.position); err != nil {
			t.Fatalf("spawn %d: %v", e.id, err)
		}
	}

	return w
}

func entityPosition(t *testing.T, snapshot protocol.Snapshot, id protocol.EntityID) mgl32.Vec2 {
	t.Helper()

	for _, e := range snapshot.Entities {
		if e.ID == id {
			return e.Position
		}
	}

	t.Fatalf("entity %d not found in snapshot %d", id, snapshot.Tick)

	return mgl32.Vec2{}
}

func assertPosition(t *testing.T, got, want mgl32.Vec2) {
	t.Helper()

	if math.Abs(float64(got.X()-want.X())) > epsilon || math.Abs(float64(got.Y()-want.Y())) > epsilon {
		t.Fatalf("position = %v, want %v", got, want)
	}
}
