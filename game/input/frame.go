package input

import "github.com/go-gl/mathgl/mgl32"

type actionSet uint32

type Frame struct {
	pressed  actionSet
	released actionSet
	held     actionSet
	mouse    Mouse
}

type Mouse struct {
	Position mgl32.Vec2
	Delta    mgl32.Vec2
	Wheel    float32
	InWindow bool

	pressed  MouseButton
	released MouseButton
	held     MouseButton
}

type MouseState struct {
	Position  mgl32.Vec2
	Delta     mgl32.Vec2
	Wheel     float32
	InWindow  bool
	Buttons   MouseButton
	Modifiers Modifier
}

func (s actionSet) has(a Action) bool {
	return s&(1<<a) != 0
}

func (f Frame) Pressed(a Action) bool {
	return f.pressed.has(a)
}

func (f Frame) Released(a Action) bool {
	return f.released.has(a)
}

func (f Frame) Held(a Action) bool {
	return f.held.has(a)
}

func (f Frame) Axis(negative, positive Action) float32 {
	var axis float32

	if f.Held(negative) {
		axis--
	}

	if f.Held(positive) {
		axis++
	}

	return axis
}

func (f Frame) Mouse() Mouse {
	return f.mouse
}

func (f Frame) Empty() bool {
	return f.pressed == 0 && f.released == 0 && f.held == 0 && f.mouse.empty()
}

func (m Mouse) Pressed(b MouseButton) bool {
	return m.pressed&b != 0
}

func (m Mouse) Released(b MouseButton) bool {
	return m.released&b != 0
}

func (m Mouse) Held(b MouseButton) bool {
	return m.held&b != 0
}

func (m Mouse) empty() bool {
	return m.pressed == 0 && m.released == 0 && m.held == 0
}
