package machine

import (
	"context"
	"fmt"
	"game/gameplay/world"
	"game/input"
	"strings"

	"github.com/AllenDang/giu"
)

const InGameStateIdentifier = "in_game"

type InGameState struct {
	world *world.World
	input input.Frame
}

func NewInGameState() *InGameState {
	return &InGameState{}
}

func (s *InGameState) Identifier() StateIdentifier {
	return InGameStateIdentifier
}

func (s *InGameState) OnEnter(_ context.Context) error {
	s.reset()

	return nil
}

func (s *InGameState) OnExit(_ context.Context) error {
	return nil
}

func (s *InGameState) Tick(_ context.Context, frame Frame) (Event, error) {
	s.input = frame.Input

	if s.input.Pressed(input.Exit) {
		return StoppedEvent, nil
	}

	return NoEvent, nil
}

func (s *InGameState) Draw(_ context.Context) error {
	return nil
}

func (s *InGameState) UI(_ context.Context) {
	giu.SingleWindow().Layout(
		giu.Label("in game"),
		giu.Label(s.describeInput()),
	)
}

func (s *InGameState) reset() {
	s.world = &world.World{}
}

func (s *InGameState) describeInput() string {
	mouse := s.input.Mouse()

	var held strings.Builder
	for action := input.MoveUp; action <= input.Exit; action++ {
		if s.input.Held(action) {
			held.WriteString(action.String())
			held.WriteString(" ")
		}
	}

	return fmt.Sprintf("held: %s| mouse: %.0f, %.0f, in window %t, L %t, R %t, M %t, wheel %.1f",
		held.String(), mouse.Position.X(), mouse.Position.Y(), mouse.InWindow,
		mouse.Held(input.ButtonLeft), mouse.Held(input.ButtonRight), mouse.Held(input.ButtonMiddle),
		mouse.Wheel)
}
