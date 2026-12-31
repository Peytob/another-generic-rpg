package graphic

import (
	"fmt"

	"github.com/go-gl/mathgl/mgl32"
)

func (g *Graphic) SetViewport(width, height int) error {
	size := mgl32.Vec2{float32(width), float32(height)}
	if width <= 0 || height <= 0 || size == g.viewport {
		return nil
	}

	g.viewport = size

	proj := mgl32.Ortho2D(0, size.X(), size.Y(), 0)
	if err := g.uniform.Uniforms().ProjectionMatrix(proj); err != nil {
		return fmt.Errorf("projection matrix: %w", err)
	}

	return nil
}

func (g *Graphic) Viewport() mgl32.Vec2 {
	return g.viewport
}
