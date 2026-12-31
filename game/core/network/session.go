package network

import (
	"context"
	"fmt"
	"time"

	"game/core/loop"
	"game/gameplay/protocol"

	"github.com/go-gl/mathgl/mgl32"
)

type Session struct {
	link     Link
	playerID protocol.EntityID
	timeline *Timeline
	ticker   loop.Fixed
	sequence uint32
}

func NewSession(link Link, playerID protocol.EntityID) (*Session, error) {
	ticker, err := loop.NewFixed(protocol.Tick)
	if err != nil {
		return nil, fmt.Errorf("command ticker: %w", err)
	}

	return &Session{
		link:     link,
		playerID: playerID,
		timeline: NewTimeline(),
		ticker:   ticker,
	}, nil
}

func (s *Session) Reset() {
	s.ticker.Reset()
	s.timeline.Reset()
	s.sequence = 0
}

func (s *Session) SendCommands(ctx context.Context, dt time.Duration, move mgl32.Vec2) error {
	for range s.ticker.Accumulate(dt) {
		s.sequence++

		command := protocol.Command{Sequence: s.sequence, Move: move}
		if err := s.link.Send(ctx, command); err != nil {
			return fmt.Errorf("send command %d: %w", s.sequence, err)
		}
	}

	return nil
}

func (s *Session) Receive(ctx context.Context, dt time.Duration) error {
	snapshots, err := s.link.Receive(ctx)
	if err != nil {
		return fmt.Errorf("receive snapshots: %w", err)
	}

	s.timeline.Push(snapshots)
	s.timeline.Advance(dt)

	return nil
}

func (s *Session) Position(id protocol.EntityID) (mgl32.Vec2, bool) {
	return s.timeline.Position(id)
}

func (s *Session) PlayerID() protocol.EntityID {
	return s.playerID
}

func (s *Session) LatestTick() uint64 {
	return s.timeline.LatestTick()
}

func (s *Session) RenderTick() float64 {
	return s.timeline.RenderTick()
}

func (s *Session) Buffered() int {
	return s.timeline.Len()
}

func (s *Session) Sequence() uint32 {
	return s.sequence
}

func (s *Session) Terminate(ctx context.Context) error {
	if err := s.link.Terminate(ctx); err != nil {
		return fmt.Errorf("link termination: %w", err)
	}

	return nil
}
