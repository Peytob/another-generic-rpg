package network

import (
	"math"
	"testing"

	"game/gameplay/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	epsilon = 1e-4

	player = protocol.EntityID(1)
	other  = protocol.EntityID(2)

	baseTick = 100
	snapped  = float64(baseTick+1) - interpolationDelay

	extraSnapshots = 4
)

func TestTimelinePush(t *testing.T) {
	t.Run("ignores stale, duplicate and out-of-order ticks", func(t *testing.T) {
		tl := NewTimeline()
		tl.Push([]protocol.Snapshot{snapshot(5), snapshot(6), snapshot(6), snapshot(4), snapshot(7), snapshot(3)})

		if got := tl.Len(); got != 3 {
			t.Fatalf("len = %d, want 3", got)
		}

		if got := tl.LatestTick(); got != 7 {
			t.Fatalf("latest tick = %d, want 7", got)
		}
	})

	t.Run("keeps only the latest snapshots", func(t *testing.T) {
		tl := NewTimeline()
		for tick := range maxBufferedSnapshots + extraSnapshots {
			tl.Push([]protocol.Snapshot{snapshot(uint64(tick + 1))})
		}

		if got := tl.Len(); got != maxBufferedSnapshots {
			t.Fatalf("len = %d, want %d", got, maxBufferedSnapshots)
		}

		if got := tl.LatestTick(); got != maxBufferedSnapshots+extraSnapshots {
			t.Fatalf("latest tick = %d, want %d", got, maxBufferedSnapshots+extraSnapshots)
		}
	})

	t.Run("reset clears the timeline", func(t *testing.T) {
		tl := snappedTimeline(t)
		tl.Reset()

		if got := tl.Len(); got != 0 {
			t.Fatalf("len = %d, want 0", got)
		}

		if got := tl.LatestTick(); got != 0 {
			t.Fatalf("latest tick = %d, want 0", got)
		}

		if got := tl.RenderTick(); got != 0 {
			t.Fatalf("render tick = %f, want 0", got)
		}

		if _, ok := tl.Position(player); ok {
			t.Fatal("position found on empty timeline")
		}
	})
}

func TestTimelineAdvance(t *testing.T) {
	t.Run("only accumulates time without snapshots", func(t *testing.T) {
		tl := NewTimeline()
		tl.Advance(protocol.Tick)

		assertRenderTick(t, tl, 1)
	})

	t.Run("snaps to target on first snapshot", func(t *testing.T) {
		tl := NewTimeline()
		tl.Advance(10 * protocol.Tick)
		tl.Push([]protocol.Snapshot{snapshot(baseTick), snapshot(baseTick + 1)})
		tl.Advance(0)

		assertRenderTick(t, tl, snapped)
	})

	t.Run("advances with frame delta", func(t *testing.T) {
		tl := snappedTimeline(t)
		tl.Advance(protocol.Tick / 2)

		assertRenderTick(t, tl, snapped+0.5)
	})

	t.Run("slews forward within threshold", func(t *testing.T) {
		tl := snappedTimeline(t)
		tl.Push([]protocol.Snapshot{snapshot(baseTick + 5), snapshot(baseTick + 6)})
		tl.Advance(0)

		assertRenderTick(t, tl, snapped+5*correctionRate)
	})

	t.Run("snaps after long lag", func(t *testing.T) {
		tl := snappedTimeline(t)
		tl.Push([]protocol.Snapshot{snapshot(baseTick + 20), snapshot(baseTick + 21)})
		tl.Advance(0)

		assertRenderTick(t, tl, float64(baseTick+21)-interpolationDelay)
	})

	t.Run("never moves backward", func(t *testing.T) {
		tl := snappedTimeline(t)
		tl.Advance((snapThreshold + 2) * protocol.Tick)

		assertRenderTick(t, tl, snapped+snapThreshold+2)

		tl.Advance(protocol.Tick)

		assertRenderTick(t, tl, snapped+snapThreshold+3)
	})
}

func TestTimelinePosition(t *testing.T) {
	t.Run("empty timeline", func(t *testing.T) {
		if _, ok := NewTimeline().Position(player); ok {
			t.Fatal("position found on empty timeline")
		}
	})

	t.Run("clamps before first snapshot", func(t *testing.T) {
		position, ok := snappedTimeline(t).Position(player)
		if !ok {
			t.Fatal("position not found")
		}

		assertPosition(t, position, mgl32.Vec2{})
	})

	t.Run("interpolates between snapshots", func(t *testing.T) {
		tl := interpolationTimeline(t)

		assertEntityPosition(t, tl, player, mgl32.Vec2{})

		tl.Advance(protocol.Tick / 2)
		assertEntityPosition(t, tl, player, mgl32.Vec2{5, 0})

		tl.Advance(protocol.Tick / 2)
		assertEntityPosition(t, tl, player, mgl32.Vec2{10, 0})

		tl.Advance(protocol.Tick / 4)
		assertEntityPosition(t, tl, player, mgl32.Vec2{12.5, 0})
	})

	t.Run("clamps after last snapshot", func(t *testing.T) {
		tl := interpolationTimeline(t)
		tl.Advance(10 * protocol.Tick)

		assertEntityPosition(t, tl, player, mgl32.Vec2{20, 0})
	})

	t.Run("keeps previous position when entity missing in next", func(t *testing.T) {
		tl := NewTimeline()
		tl.Push([]protocol.Snapshot{
			{Tick: baseTick, Entities: []protocol.EntityState{{ID: player}, {ID: other}}},
			{Tick: baseTick + 1, Entities: []protocol.EntityState{{ID: player, Position: mgl32.Vec2{10, 0}}}},
			{Tick: baseTick + 2, Entities: []protocol.EntityState{{ID: player, Position: mgl32.Vec2{20, 0}}}},
		})
		tl.Advance(0)
		tl.Advance(protocol.Tick / 2)

		assertEntityPosition(t, tl, player, mgl32.Vec2{5, 0})
		assertEntityPosition(t, tl, other, mgl32.Vec2{})
	})

	t.Run("unknown entity", func(t *testing.T) {
		if _, ok := snappedTimeline(t).Position(protocol.EntityID(42)); ok {
			t.Fatal("unknown entity found")
		}
	})
}

func snapshot(tick uint64) protocol.Snapshot {
	return positionedSnapshot(tick, 0)
}

func positionedSnapshot(tick uint64, x float32) protocol.Snapshot {
	return protocol.Snapshot{
		Tick:     tick,
		Entities: []protocol.EntityState{{ID: player, Position: mgl32.Vec2{x, 0}}},
	}
}

func snappedTimeline(t *testing.T) *Timeline {
	t.Helper()

	tl := NewTimeline()
	tl.Push([]protocol.Snapshot{snapshot(baseTick), snapshot(baseTick + 1)})
	tl.Advance(0)

	return tl
}

func interpolationTimeline(t *testing.T) *Timeline {
	t.Helper()

	tl := NewTimeline()
	tl.Push([]protocol.Snapshot{
		positionedSnapshot(baseTick, 0),
		positionedSnapshot(baseTick+1, 10),
		positionedSnapshot(baseTick+2, 20),
	})
	tl.Advance(0)

	return tl
}

func assertRenderTick(t *testing.T, tl *Timeline, want float64) {
	t.Helper()

	if got := tl.RenderTick(); math.Abs(got-want) > epsilon {
		t.Fatalf("render tick = %f, want %f", got, want)
	}
}

func assertEntityPosition(t *testing.T, tl *Timeline, id protocol.EntityID, want mgl32.Vec2) {
	t.Helper()

	got, ok := tl.Position(id)
	if !ok {
		t.Fatalf("entity %d not found", id)
	}

	assertPosition(t, got, want)
}

func assertPosition(t *testing.T, got, want mgl32.Vec2) {
	t.Helper()

	if math.Abs(float64(got.X()-want.X())) > epsilon || math.Abs(float64(got.Y()-want.Y())) > epsilon {
		t.Fatalf("position = %v, want %v", got, want)
	}
}
