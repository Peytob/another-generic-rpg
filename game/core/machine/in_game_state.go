package machine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"game/core/loop"
	"game/core/network"
	"game/gameplay/protocol"
	"game/graphic"
	"game/graphic/camera"
	"game/graphic/drawable"
	"game/graphic/scene"
	"game/graphic/shader"
	"game/graphic/textures"
	"game/input"
	"game/pkg/math/shape"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	InGameStateIdentifier = "in_game"

	sceneTiles  = 16
	avatarScale = 0.5
	center      = 0.5
)

type InGameState struct {
	graphic  *graphic.Graphic
	link     network.Link
	playerID protocol.EntityID

	camera   *camera.Camera
	timeline *network.Timeline
	ticker   loop.Fixed
	sequence uint32

	program shader.Program
	texture textures.Texture
	tiles   []*scene.Sprite
	avatar  *scene.Sprite
	canvas  *drawable.Canvas

	input input.Frame
}

func NewInGameState(g *graphic.Graphic, link network.Link, playerID protocol.EntityID) *InGameState {
	return &InGameState{
		graphic:  g,
		link:     link,
		playerID: playerID,
		canvas:   drawable.NewCanvas(),
		timeline: network.NewTimeline(),
	}
}

func (s *InGameState) Identifier() StateIdentifier {
	return InGameStateIdentifier
}

func (s *InGameState) OnEnter(_ context.Context) error {
	s.reset()

	ticker, err := loop.NewFixed(protocol.Tick)
	if err != nil {
		return fmt.Errorf("command ticker: %w", err)
	}
	s.ticker = ticker

	if err := s.buildScene(); err != nil {
		return fmt.Errorf("building scene: %w", err)
	}

	return nil
}

func (s *InGameState) OnExit(_ context.Context) error {
	return nil
}

func (s *InGameState) Tick(ctx context.Context, frame Frame) (Event, error) {
	s.input = frame.Input
	s.camera.SetArea(frame.Viewport)

	if err := s.sendCommands(ctx, frame.Dt); err != nil {
		return NoEvent, err
	}

	if err := s.receiveSnapshots(ctx, frame.Dt); err != nil {
		return NoEvent, err
	}

	if s.input.Pressed(input.Exit) {
		return StoppedEvent, nil
	}

	return NoEvent, nil
}

func (s *InGameState) Draw(ctx context.Context) error {
	position, visible := s.timeline.Position(s.playerID)
	if visible {
		s.avatar.Transformation().SetPosition(position.X(), position.Y())
		s.camera.SetPosition(position.Sub(s.camera.Area().Mul(center)))
	}

	uniforms := s.graphic.Uniform().Uniforms()
	if err := uniforms.ViewMatrix(s.camera.ViewMatrix()); err != nil {
		return fmt.Errorf("view matrix: %w", err)
	}

	s.canvas.Reset()
	for _, tile := range s.tiles {
		s.canvas.Draw(tile, drawable.DefaultCanvasOpts())
	}

	if visible {
		s.canvas.Draw(s.avatar, drawable.DefaultCanvasOpts())
	}

	opts := drawable.DrawOpts{Program: s.program, Texture: s.texture}
	if err := s.graphic.Drawer().Draw(ctx, s.canvas, opts); err != nil {
		return fmt.Errorf("drawing scene: %w", err)
	}

	return nil
}

func (s *InGameState) UI(_ context.Context) {
	giu.SingleWindow().Layout(
		giu.Label("in game"),
		giu.Label(s.debugInfo()),
	)
}

func (s *InGameState) reset() {
	s.camera = camera.NewCamera()
	s.timeline.Reset()
	s.sequence = 0
}

func (s *InGameState) buildScene() error {
	program, ok := s.graphic.Shader().Program(graphic.SpriteProgram)
	if !ok {
		return fmt.Errorf("%w: %s", ErrProgramNotFound, graphic.SpriteProgram)
	}

	texture, ok := s.graphic.Textures().Texture(graphic.TileTexture)
	if !ok {
		return fmt.Errorf("%w: %s", ErrTextureNotFound, graphic.TileTexture)
	}

	s.program, s.texture = program, texture
	s.tiles = make([]*scene.Sprite, 0, sceneTiles*sceneTiles)

	width, height := float32(texture.Width), float32(texture.Height)
	tile, fullTexture := shape.NewRect(width, height), shape.NewRect(1, 1)

	for row := range sceneTiles {
		for col := range sceneTiles {
			sprite := scene.NewSprite(tile, fullTexture)
			sprite.Transformation().SetPosition(float32(col)*width, float32(row)*height)

			s.tiles = append(s.tiles, sprite)
		}
	}

	s.avatar = scene.NewSprite(shape.NewRect(width*avatarScale, height*avatarScale), fullTexture)

	return nil
}

func (s *InGameState) sendCommands(ctx context.Context, dt time.Duration) error {
	direction := s.direction()

	for range s.ticker.Accumulate(dt) {
		s.sequence++

		command := protocol.Command{Sequence: s.sequence, Move: direction}
		if err := s.link.Send(ctx, command); err != nil {
			return fmt.Errorf("send command %d: %w", s.sequence, err)
		}
	}

	return nil
}

func (s *InGameState) receiveSnapshots(ctx context.Context, dt time.Duration) error {
	snapshots, err := s.link.Receive(ctx)
	if err != nil {
		return fmt.Errorf("receive snapshots: %w", err)
	}

	s.timeline.Push(snapshots)
	s.timeline.Advance(dt)

	return nil
}

func (s *InGameState) direction() mgl32.Vec2 {
	var direction mgl32.Vec2

	if s.input.Held(input.MoveLeft) {
		direction[0]--
	}

	if s.input.Held(input.MoveRight) {
		direction[0]++
	}

	if s.input.Held(input.MoveUp) {
		direction[1]--
	}

	if s.input.Held(input.MoveDown) {
		direction[1]++
	}

	if direction.Len() > 0 {
		direction = direction.Normalize()
	}

	return direction
}

func (s *InGameState) debugInfo() string {
	mouse := s.input.Mouse()
	avatar, _ := s.timeline.Position(s.playerID)

	var held strings.Builder
	for action := input.MoveUp; action <= input.Exit; action++ {
		if s.input.Held(action) {
			held.WriteString(action.String())
			held.WriteString(" ")
		}
	}

	return fmt.Sprintf("held: %s| tick: %d, render %.2f| commands: %d| buffered: %d| avatar: %.1f, %.1f| "+
		"mouse: %.0f, %.0f, in window %t, L %t, R %t, M %t, wheel %.1f",
		held.String(), s.timeline.LatestTick(), s.timeline.RenderTick(), s.sequence, s.timeline.Len(),
		avatar.X(), avatar.Y(), mouse.Position.X(), mouse.Position.Y(), mouse.InWindow,
		mouse.Held(input.ButtonLeft), mouse.Held(input.ButtonRight), mouse.Held(input.ButtonMiddle),
		mouse.Wheel)
}
