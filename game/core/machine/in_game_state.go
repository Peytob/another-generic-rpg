package machine

import (
	"context"
	"fmt"
	"game/gameplay/world"
	"game/graphic"
	"game/graphic/camera"
	"game/graphic/drawable"
	"game/graphic/scene"
	"game/graphic/shader"
	"game/graphic/textures"
	"game/input"
	"game/pkg/math/shape"
	"strings"
	"time"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	InGameStateIdentifier = "in_game"

	cameraSpeed = 256.0
	sceneTiles  = 16
)

type InGameState struct {
	graphic *graphic.Graphic
	camera  *camera.Camera

	program shader.Program
	texture textures.Texture
	sprites []*scene.Sprite
	canvas  *drawable.Canvas

	world *world.World
	input input.Frame
}

func NewInGameState(g *graphic.Graphic) *InGameState {
	return &InGameState{
		graphic: g,
		canvas:  drawable.NewCanvas(),
	}
}

func (s *InGameState) Identifier() StateIdentifier {
	return InGameStateIdentifier
}

func (s *InGameState) OnEnter(_ context.Context) error {
	s.reset()

	if err := s.buildScene(); err != nil {
		return fmt.Errorf("building scene: %w", err)
	}

	return nil
}

func (s *InGameState) OnExit(_ context.Context) error {
	return nil
}

func (s *InGameState) Tick(_ context.Context, frame Frame) (Event, error) {
	s.input = frame.Input
	s.camera.SetArea(frame.Viewport)
	s.moveCamera(frame.Dt)

	if s.input.Pressed(input.Exit) {
		return StoppedEvent, nil
	}

	return NoEvent, nil
}

func (s *InGameState) Draw(ctx context.Context) error {
	uniforms := s.graphic.Uniform().Uniforms()
	if err := uniforms.ViewMatrix(s.camera.ViewMatrix()); err != nil {
		return fmt.Errorf("view matrix: %w", err)
	}

	s.canvas.Reset()
	for _, sprite := range s.sprites {
		s.canvas.Draw(sprite, drawable.DefaultCanvasOpts())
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
	s.world = &world.World{}
	s.camera = camera.NewCamera()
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
	s.sprites = make([]*scene.Sprite, 0, sceneTiles*sceneTiles)

	width, height := float32(texture.Width), float32(texture.Height)
	tile, fullTexture := shape.NewRect(width, height), shape.NewRect(1, 1)

	for row := range sceneTiles {
		for col := range sceneTiles {
			sprite := scene.NewSprite(tile, fullTexture)
			sprite.Transformation().SetPosition(float32(col)*width, float32(row)*height)

			s.sprites = append(s.sprites, sprite)
		}
	}

	return nil
}

func (s *InGameState) moveCamera(dt time.Duration) {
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

	s.camera.Move(direction.Mul(float32(cameraSpeed * dt.Seconds())))
}

func (s *InGameState) debugInfo() string {
	mouse := s.input.Mouse()
	position := s.camera.Position()

	var held strings.Builder
	for action := input.MoveUp; action <= input.Exit; action++ {
		if s.input.Held(action) {
			held.WriteString(action.String())
			held.WriteString(" ")
		}
	}

	return fmt.Sprintf("held: %s| camera: %.0f, %.0f| mouse: %.0f, %.0f, in window %t, "+
		"L %t, R %t, M %t, wheel %.1f",
		held.String(), position.X(), position.Y(), mouse.Position.X(), mouse.Position.Y(), mouse.InWindow,
		mouse.Held(input.ButtonLeft), mouse.Held(input.ButtonRight), mouse.Held(input.ButtonMiddle),
		mouse.Wheel)
}
