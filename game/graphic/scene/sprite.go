package scene

import (
	"game/graphic/drawable"
	"game/pkg/math"
	"game/pkg/math/shape"
)

// Sprite just textured rect with transformation
type Sprite struct {
	transformation *math.Transformation
	rect           shape.Rect
	textureRect    shape.Rect
}

func NewSprite(rect shape.Rect, textureRect shape.Rect) *Sprite {
	return &Sprite{
		transformation: math.NewTransformation(),
		rect:           rect,
		textureRect:    textureRect,
	}
}

func (s *Sprite) Transformation() *math.Transformation {
	return s.transformation
}

func (s *Sprite) LocalRect() shape.Rect {
	return s.rect
}

func (s *Sprite) TextureRect() shape.Rect {
	return s.textureRect
}

func (s *Sprite) Vertices() drawable.VertexData {
	// TODO: avoid per-frame allocations: move constant indexes to a package-level variable,
	// cache vertices with invalidation on transformation or rect change
	transform := s.transformation.Transform()
	points := s.rect.GetPoints()
	texturePoints := s.textureRect.GetPoints()

	vertices := make([]drawable.Vertex, len(points))
	for i := range points {
		vertices[i] = drawable.Vertex{
			Position:           transform.TransformPoint(points[i]),
			TextureCoordinates: texturePoints[i],
		}
	}

	return drawable.VertexData{
		Vertices: vertices,
		Indexes: []uint32{
			0, 1, 2,
			3, 4, 5,
		},
	}
}
