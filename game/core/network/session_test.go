package network

import (
	"context"
	"errors"
	"math"
	"testing"

	"game/gameplay/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

const twoHalfTicks = 5 * protocol.Tick / 2

var errLink = errors.New("link failed")

type fakeLink struct {
	sent     []protocol.Command
	received []protocol.Snapshot

	err error
}

func (l *fakeLink) Send(_ context.Context, command protocol.Command) error {
	if l.err != nil {
		return l.err
	}

	l.sent = append(l.sent, command)

	return nil
}

func (l *fakeLink) Receive(_ context.Context) ([]protocol.Snapshot, error) {
	if l.err != nil {
		return nil, l.err
	}

	return l.received, nil
}

func (l *fakeLink) Terminate(_ context.Context) error {
	return l.err
}

func TestSessionSendCommands(t *testing.T) {
	t.Run("sends a command per accumulated tick", func(t *testing.T) {
		link := &fakeLink{}
		s := newTestSession(t, link)
		move := mgl32.Vec2{1, 0}

		if err := s.SendCommands(t.Context(), twoHalfTicks, move); err != nil {
			t.Fatalf("send commands: %v", err)
		}

		if len(link.sent) != 2 {
			t.Fatalf("sent = %d, want 2", len(link.sent))
		}

		for i, command := range link.sent {
			if command.Sequence != uint32(i+1) || command.Move != move {
				t.Fatalf("command %d = %+v, want sequence %d and move %v", i, command, i+1, move)
			}
		}

		if got := s.Sequence(); got != uint32(len(link.sent)) {
			t.Fatalf("sequence = %d, want %d", got, len(link.sent))
		}
	})

	t.Run("wraps link error", func(t *testing.T) {
		s := newTestSession(t, &fakeLink{err: errLink})

		err := s.SendCommands(t.Context(), protocol.Tick, mgl32.Vec2{})

		if !errors.Is(err, errLink) {
			t.Fatalf("err = %v, want %v", err, errLink)
		}
	})
}

func TestSessionReceive(t *testing.T) {
	t.Run("pushes snapshots and advances timeline", func(t *testing.T) {
		link := &fakeLink{received: []protocol.Snapshot{snapshot(baseTick), snapshot(baseTick + 1)}}
		s := newTestSession(t, link)

		if err := s.Receive(t.Context(), 0); err != nil {
			t.Fatalf("receive: %v", err)
		}

		if got := s.Buffered(); got != len(link.received) {
			t.Fatalf("buffered = %d, want %d", got, len(link.received))
		}

		if got := s.LatestTick(); got != baseTick+1 {
			t.Fatalf("latest tick = %d, want %d", got, baseTick+1)
		}

		if got := s.RenderTick(); math.Abs(got-snapped) > epsilon {
			t.Fatalf("render tick = %f, want %f", got, snapped)
		}

		if err := s.Receive(t.Context(), protocol.Tick/2); err != nil {
			t.Fatalf("receive: %v", err)
		}

		if got := s.Buffered(); got != len(link.received) {
			t.Fatalf("buffered after stale push = %d, want %d", got, len(link.received))
		}

		if got := s.RenderTick(); math.Abs(got-snapped-0.5) > epsilon {
			t.Fatalf("render tick = %f, want %f", got, snapped+0.5)
		}
	})

	t.Run("wraps link error", func(t *testing.T) {
		s := newTestSession(t, &fakeLink{err: errLink})

		if err := s.Receive(t.Context(), protocol.Tick); !errors.Is(err, errLink) {
			t.Fatalf("err = %v, want %v", err, errLink)
		}
	})
}

func TestSessionPosition(t *testing.T) {
	link := &fakeLink{received: []protocol.Snapshot{
		positionedSnapshot(baseTick, 0),
		positionedSnapshot(baseTick+1, 10),
		positionedSnapshot(baseTick+2, 20),
	}}
	s := newTestSession(t, link)

	if err := s.Receive(t.Context(), 0); err != nil {
		t.Fatalf("receive: %v", err)
	}

	if err := s.Receive(t.Context(), protocol.Tick/2); err != nil {
		t.Fatalf("receive: %v", err)
	}

	if got := s.PlayerID(); got != player {
		t.Fatalf("player id = %d, want %d", got, player)
	}

	position, ok := s.Position(s.PlayerID())
	if !ok {
		t.Fatal("player position not found")
	}

	want := mgl32.Vec2{5, 0}
	if position != want {
		t.Fatalf("position = %v, want %v", position, want)
	}
}

func TestSessionReset(t *testing.T) {
	link := &fakeLink{received: []protocol.Snapshot{snapshot(baseTick), snapshot(baseTick + 1)}}
	s := newTestSession(t, link)

	if err := s.SendCommands(t.Context(), protocol.Tick/2, mgl32.Vec2{}); err != nil {
		t.Fatalf("send commands: %v", err)
	}

	if err := s.Receive(t.Context(), 0); err != nil {
		t.Fatalf("receive: %v", err)
	}

	s.Reset()

	if got := s.Sequence(); got != 0 {
		t.Fatalf("sequence = %d, want 0", got)
	}

	if got := s.Buffered(); got != 0 {
		t.Fatalf("buffered = %d, want 0", got)
	}

	if got := s.RenderTick(); got != 0 {
		t.Fatalf("render tick = %f, want 0", got)
	}

	if err := s.SendCommands(t.Context(), protocol.Tick/2, mgl32.Vec2{}); err != nil {
		t.Fatalf("send commands after reset: %v", err)
	}

	if got := len(link.sent); got != 0 {
		t.Fatalf("sent = %d, want 0: remainder must be cleared", got)
	}
}

func TestSessionTerminate(t *testing.T) {
	t.Run("terminates link", func(t *testing.T) {
		if err := newTestSession(t, &fakeLink{}).Terminate(t.Context()); err != nil {
			t.Fatalf("terminate: %v", err)
		}
	})

	t.Run("wraps link error", func(t *testing.T) {
		err := newTestSession(t, &fakeLink{err: errLink}).Terminate(t.Context())

		if !errors.Is(err, errLink) {
			t.Fatalf("err = %v, want %v", err, errLink)
		}
	})
}

func newTestSession(t *testing.T, link Link) *Session {
	t.Helper()

	s, err := NewSession(link, player)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}

	return s
}
