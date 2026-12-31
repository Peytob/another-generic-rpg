package input

import "strconv"

type Action int

const (
	MoveUp Action = iota
	MoveDown
	MoveLeft
	MoveRight
	Exit
)

func (a Action) String() string {
	switch a {
	case MoveUp:
		return "MoveUp"
	case MoveDown:
		return "MoveDown"
	case MoveLeft:
		return "MoveLeft"
	case MoveRight:
		return "MoveRight"
	case Exit:
		return "Exit"
	default:
		return strconv.Itoa(int(a))
	}
}

type KeyAction int

const (
	KeyPress KeyAction = iota
	KeyRelease
	KeyRepeat
)

type Modifier int

const (
	ModNone    Modifier = 0
	ModShift   Modifier = 1 << 0
	ModControl Modifier = 1 << 1
	ModAlt     Modifier = 1 << 2
	ModSuper   Modifier = 1 << 3
)

type MouseButton uint8

const (
	ButtonLeft MouseButton = 1 << iota
	ButtonRight
	ButtonMiddle
	Button4
	Button5
)
