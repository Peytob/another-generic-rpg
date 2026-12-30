package machine

import (
	"context"
	"fmt"
	"strings"

	"game/core/network"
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
	graphic *graphic.Graphic
	camera  *camera.Camera
	session *network.Session

	data InGameData
}

type InGameData struct {
	Program shader.Program
	Texture textures.Texture
	Tiles   []*scene.Sprite
	Avatar  *scene.Sprite
	Canvas  *drawable.Canvas
}

func NewInGameState(g *graphic.Graphic, cam *camera.Camera, session *network.Session) *InGameState {
	return &InGameState{
		graphic: g,
		camera:  cam,
		session: session,
		data:    InGameData{Canvas: drawable.NewCanvas()},
	}
}

func (s *InGameState) Identifier() StateIdentifier {
	return InGameStateIdentifier
}

func (s *InGameState) OnEnter(_ context.Context) error {
	s.camera.SetPosition(mgl32.Vec2{})
	s.session.Reset()
	s.data = InGameData{Canvas: drawable.NewCanvas()}

	if err := s.buildScene(); err != nil {
		return fmt.Errorf("building scene: %w", err)
	}

	return nil
}

func (s *InGameState) OnExit(_ context.Context) error {
	return nil
}

func (s *InGameState) Tick(ctx context.Context, frame Frame) (Event, error) {
	s.camera.SetArea(frame.Viewport)

	if err := s.session.SendCommands(ctx, frame.Dt, direction(frame.Input)); err != nil {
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
		s.data.Avatar.Transformation().SetPosition(position.X(), position.Y())
		s.camera.SetPosition(position.Sub(s.camera.Area().Mul(center)))
	}

	uniforms := s.graphic.Uniform().Uniforms()
	if err := uniforms.ViewMatrix(s.camera.ViewMatrix()); err != nil {
		return fmt.Errorf("view matrix: %w", err)
	}

	s.data.Canvas.Reset()
	for _, tile := range s.data.Tiles {
		s.data.Canvas.Draw(tile, drawable.DefaultCanvasOpts())
	}

	if visible {
		s.data.Canvas.Draw(s.data.Avatar, drawable.DefaultCanvasOpts())
	}

	opts := drawable.DrawOpts{Program: s.data.Program, Texture: s.data.Texture}
	if err := s.graphic.Drawer().Draw(ctx, s.data.Canvas, opts); err != nil {
		return fmt.Errorf("drawing scene: %w", err)
	}

	return nil
}

func (s *InGameState) UI(_ context.Context, frame Frame) {
	giu.SingleWindow().Layout(
		giu.Label("in game"),
		giu.Label(s.debugInfo(frame.Input)),
	)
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

	s.data.Program, s.data.Texture = program, texture
	s.data.Tiles = make([]*scene.Sprite, 0, sceneTiles*sceneTiles)

	width, height := float32(texture.Width), float32(texture.Height)
	tile, fullTexture := shape.NewRect(width, height), shape.NewRect(1, 1)

	for row := range sceneTiles {
		for col := range sceneTiles {
			sprite := scene.NewSprite(tile, fullTexture)
			sprite.Transformation().SetPosition(float32(col)*width, float32(row)*height)

			s.data.Tiles = append(s.data.Tiles, sprite)
		}
	}

	s.data.Avatar = scene.NewSprite(shape.NewRect(width*avatarScale, height*avatarScale), fullTexture)

	return nil
}

func (s *InGameState) debugInfo(frame input.Frame) string {
	mouse := frame.Mouse()
	avatar, _ := s.session.Position(s.session.PlayerID())

	var held strings.Builder
	for action := input.MoveUp; action <= input.Exit; action++ {
		if frame.Held(action) {
			held.WriteString(action.String())
			held.WriteString(" ")
		}
	}

	return fmt.Sprintf("held: %s| tick: %d, render %.2f| commands: %d| buffered: %d| avatar: %.1f, %.1f| "+
		"mouse: %.0f, %.0f, in window %t, L %t, R %t, M %t, wheel %.1f",
		held.String(), s.session.LatestTick(), s.session.RenderTick(), s.session.Sequence(), s.session.Buffered(),
		avatar.X(), avatar.Y(), mouse.Position.X(), mouse.Position.Y(), mouse.InWindow,
		mouse.Held(input.ButtonLeft), mouse.Held(input.ButtonRight), mouse.Held(input.ButtonMiddle),
		mouse.Wheel)
}

func direction(frame input.Frame) mgl32.Vec2 {
	var direction mgl32.Vec2

	if frame.Held(input.MoveLeft) {
		direction[0]--
	}

	if frame.Held(input.MoveRight) {
		direction[0]++
	}

	if frame.Held(input.MoveUp) {
		direction[1]--
	}

	if frame.Held(input.MoveDown) {
		direction[1]++
	}

	if direction.Len() > 0 {
		direction = direction.Normalize()
	}

	return direction
}
