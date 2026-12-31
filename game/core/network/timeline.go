package network

import (
	"slices"
	"time"

	"game/gameplay/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	maxBufferedSnapshots = 16

	interpolationDelay = 2.0
	snapThreshold      = 8.0
	correctionRate     = 0.1
)

type Timeline struct {
	snapshots  []protocol.Snapshot
	renderTick float64
	started    bool
}

func NewTimeline() *Timeline {
	return &Timeline{
		snapshots: make([]protocol.Snapshot, 0, maxBufferedSnapshots),
	}
}

func (t *Timeline) Reset() {
	t.snapshots = slices.Delete(t.snapshots, 0, len(t.snapshots))
	t.renderTick = 0
	t.started = false
}

func (t *Timeline) Push(snapshots []protocol.Snapshot) {
	for _, snapshot := range snapshots {
		last := len(t.snapshots) - 1
		if last >= 0 && snapshot.Tick <= t.snapshots[last].Tick {
			continue
		}

		if len(t.snapshots) == maxBufferedSnapshots {
			t.snapshots = slices.Delete(t.snapshots, 0, 1)
		}

		t.snapshots = append(t.snapshots, snapshot)
	}
}

func (t *Timeline) Advance(dt time.Duration) {
	t.renderTick += float64(dt) / float64(protocol.Tick)
	if len(t.snapshots) == 0 {
		return
	}

	target := float64(t.LatestTick()) - interpolationDelay
	diff := target - t.renderTick

	switch {
	case !t.started:
		t.renderTick, t.started = target, true
	case diff > snapThreshold:
		t.renderTick = target
	case diff > 0:
		t.renderTick += diff * correctionRate
	}
}

func (t *Timeline) Position(id protocol.EntityID) (mgl32.Vec2, bool) {
	i := t.beforeRender()
	if i < 0 {
		return mgl32.Vec2{}, false
	}

	position, ok := entityPosition(t.snapshots[i], id)
	if !ok {
		return mgl32.Vec2{}, false
	}

	if i == len(t.snapshots)-1 {
		return position, true
	}

	next, ok := entityPosition(t.snapshots[i+1], id)
	if !ok {
		return position, true
	}

	return position.Add(next.Sub(position).Mul(t.alpha(i))), true
}

func (t *Timeline) LatestTick() uint64 {
	if len(t.snapshots) == 0 {
		return 0
	}

	return t.snapshots[len(t.snapshots)-1].Tick
}

func (t *Timeline) Len() int {
	return len(t.snapshots)
}

func (t *Timeline) RenderTick() float64 {
	return t.renderTick
}

func (t *Timeline) beforeRender() int {
	if len(t.snapshots) == 0 {
		return -1
	}

	i := 0
	for i < len(t.snapshots)-1 && float64(t.snapshots[i+1].Tick) <= t.renderTick {
		i++
	}

	return i
}

func (t *Timeline) alpha(i int) float32 {
	from, to := float64(t.snapshots[i].Tick), float64(t.snapshots[i+1].Tick)

	return float32(min(max((t.renderTick-from)/(to-from), 0), 1))
}

func entityPosition(snapshot protocol.Snapshot, id protocol.EntityID) (mgl32.Vec2, bool) {
	for _, e := range snapshot.Entities {
		if e.ID == id {
			return e.Position, true
		}
	}

	return mgl32.Vec2{}, false
}
