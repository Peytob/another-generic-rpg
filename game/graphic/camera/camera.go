package camera

import "github.com/go-gl/mathgl/mgl32"

const center = 0.5

type Camera struct {
	position mgl32.Vec2
	area     mgl32.Vec2
}

func NewCamera() *Camera {
	return &Camera{}
}

func (c *Camera) Position() mgl32.Vec2 {
	return c.position
}

func (c *Camera) Move(delta mgl32.Vec2) {
	c.position = c.position.Add(delta)
}

func (c *Camera) SetPosition(position mgl32.Vec2) {
	c.position = position
}

func (c *Camera) SetCenter(point mgl32.Vec2) {
	c.position = point.Sub(c.area.Mul(center))
}

func (c *Camera) Area() mgl32.Vec2 {
	return c.area
}

func (c *Camera) SetArea(size mgl32.Vec2) {
	c.area = size
}

func (c *Camera) ViewMatrix() mgl32.Mat4 {
	return mgl32.Translate3D(-c.position.X(), -c.position.Y(), 0)
}
