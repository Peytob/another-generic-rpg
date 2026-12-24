package client

import "game/input"

func defaultBindings() input.Bindings {
	return input.NewBindingsBuilder().
		Key(input.KeyW, input.ModNone, input.MoveUp).
		Key(input.KeyUp, input.ModNone, input.MoveUp).
		Key(input.KeyS, input.ModNone, input.MoveDown).
		Key(input.KeyDown, input.ModNone, input.MoveDown).
		Key(input.KeyA, input.ModNone, input.MoveLeft).
		Key(input.KeyLeft, input.ModNone, input.MoveLeft).
		Key(input.KeyD, input.ModNone, input.MoveRight).
		Key(input.KeyRight, input.ModNone, input.MoveRight).
		Key(input.KeyEscape, input.ModNone, input.Exit).
		MustBuild()
}
