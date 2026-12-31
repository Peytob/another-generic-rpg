package scene

import (
	"context"
	"fmt"

	"game/graphic/drawable"
)

type Scene struct {
	drawables []drawable.Drawable
	canvas    *drawable.Canvas
	opts      drawable.DrawOpts
}

func NewScene(opts drawable.DrawOpts) *Scene {
	return &Scene{
		canvas: drawable.NewCanvas(),
		opts:   opts,
	}
}

func (s *Scene) Add(d drawable.Drawable) {
	s.drawables = append(s.drawables, d)
}

func (s *Scene) Draw(ctx context.Context, drawer drawable.VertexDrawer) error {
	s.canvas.Reset()
	for _, d := range s.drawables {
		s.canvas.Draw(d, drawable.DefaultCanvasOpts())
	}

	if err := drawer.Draw(ctx, s.canvas, s.opts); err != nil {
		return fmt.Errorf("draw scene: %w", err)
	}

	return nil
}
