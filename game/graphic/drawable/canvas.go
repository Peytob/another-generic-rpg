package drawable

import (
	"game/pkg/math"
)

const (
	defaultCanvasBufferSize = 1024
	indicesPerVertexHint    = 3
)

// Canvas base low-level type to accumulate renderable objects into one buffer
type Canvas struct {
	// vertices vertex data (drawable local coordinates, ie after model and drawable transformations)
	vertices []Vertex

	// elements EBO data (just 1,2,3,4,5 ... for now)
	elements []uint32
}

func NewCanvas() *Canvas {
	return NewCanvasCustomBuffer(defaultCanvasBufferSize)
}

func NewCanvasCustomBuffer(bufferSizeVertexes uint32) *Canvas {
	return &Canvas{
		vertices: make([]Vertex, 0, bufferSizeVertexes),
		elements: make([]uint32, 0, bufferSizeVertexes*indicesPerVertexHint),
	}
}

type CanvasOpts struct {
	Transform math.Transform
}

func DefaultCanvasOpts() CanvasOpts {
	return CanvasOpts{
		Transform: math.NoTransform(),
	}
}

func (c *Canvas) Empty() bool {
	return len(c.vertices) == 0
}

func (c *Canvas) Reset() {
	c.vertices = c.vertices[:0]
	c.elements = c.elements[:0]
}

func (c *Canvas) Draw(drawable Drawable, opts CanvasOpts) {
	d := drawable.Vertices()
	startIndex := uint32(len(c.vertices))

	for _, vertex := range d.Vertices {
		c.vertices = append(c.vertices, Vertex{
			Position:           opts.Transform.TransformPoint(vertex.Position),
			TextureCoordinates: vertex.TextureCoordinates,
		})
	}

	for _, index := range d.Indexes {
		c.elements = append(c.elements, startIndex+index)
	}
}

func (c *Canvas) Vertices() VertexData {
	return VertexData{
		Vertices: c.vertices,
		Indexes:  c.elements,
	}
}
