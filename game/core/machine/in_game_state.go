package machine

import (
	"context"
	"fmt"

	"game/core/network"
	"game/graphic"
	"game/graphic/camera"
	"game/graphic/scene"
	"game/input"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

const InGameStateIdentifier = "in_game"

type InGameState struct {
	graphic *graphic.Graphic
	session *network.Session

	data inGameData
}

type inGameData struct {
	Player *scene.Sprite
	Camera *camera.Camera
	Scene  *scene.Scene
}

func NewInGameState(g *graphic.Graphic, session *network.Session) *InGameState {
	return &InGameState{
		graphic: g,
		session: session,
	}
}

func (s *InGameState) Identifier() StateIdentifier {
	return InGameStateIdentifier
}

func (s *InGameState) OnEnter(_ context.Context) error {
	s.session.Reset()

	scn, player, err := buildInGameScene(s.graphic)
	if err != nil {
		return fmt.Errorf("building scene: %w", err)
	}

	s.data = inGameData{
		Camera: camera.NewCamera(),
		Player: player,
		Scene:  scn,
	}

	return nil
}

func (s *InGameState) OnExit(_ context.Context) error {
	return nil
}

func (s *InGameState) Tick(ctx context.Context, frame Frame) (Event, error) {
	s.data.Camera.SetArea(frame.Viewport)

	if err := s.session.SendCommands(ctx, frame.Dt, moveDirection(frame.Input)); err != nil {
		return NoEvent, fmt.Errorf("sending commands: %w", err)
	}

	if err := s.session.Receive(ctx, frame.Dt); err != nil {
		return NoEvent, fmt.Errorf("receiving snapshots: %w", err)
	}

	if frame.Input.Pressed(input.Exit) {
		return StoppedEvent, nil
	}

	return NoEvent, nil
}

func (s *InGameState) Draw(ctx context.Context) error {
	position, visible := s.session.Position(s.session.PlayerID())
	if visible {
		s.data.Player.Transformation().SetPosition(position.X(), position.Y())
		s.data.Camera.SetCenter(position)
	}

	uniforms := s.graphic.Uniform().Uniforms()
	if err := uniforms.ViewMatrix(s.data.Camera.ViewMatrix()); err != nil {
		return fmt.Errorf("view matrix: %w", err)
	}

	if err := s.data.Scene.Draw(ctx, s.graphic.Drawer()); err != nil {
		return fmt.Errorf("drawing scene: %w", err)
	}

	return nil
}

func (s *InGameState) UI(_ context.Context, frame Frame) {
	giu.SingleWindow().Layout(
		giu.Label("in game"),
		giu.Label(inGameDebugInfo(frame.Input, s.session)),
	)
}

func moveDirection(frame input.Frame) mgl32.Vec2 {
	direction := mgl32.Vec2{
		frame.Axis(input.MoveLeft, input.MoveRight),
		frame.Axis(input.MoveUp, input.MoveDown),
	}

	if direction.Len() > 0 {
		direction = direction.Normalize()
	}

	return direction
}
