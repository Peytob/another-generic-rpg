package input

import (
	"testing"
)

func TestCollectorPressReleaseSnapshot(t *testing.T) {
	t.Parallel()

	c := NewCollector(testBindings())

	frame := c.Drain(MouseState{})
	if !frame.Empty() {
		t.Fatal("empty collector should drain an empty frame")
	}

	c.Keyboard(KeyW, ModNone, KeyPress)
	c.Keyboard(KeyS, ModNone, KeyPress)
	c.Keyboard(KeyS, ModNone, KeyRelease)

	frame = c.Drain(MouseState{})
	if !frame.Pressed(MoveUp) || !frame.Pressed(MoveDown) {
		t.Error("both pressed actions should be in the snapshot")
	}
	if !frame.Released(MoveDown) {
		t.Error("released action should be in the snapshot")
	}
	if !frame.Held(MoveUp) {
		t.Error("MoveUp should be held while never released")
	}
	if frame.Held(MoveDown) {
		t.Error("MoveDown should not be held after release")
	}

	// Press and release events are per-frame and must not leak into the
	// next snapshot; held state persists.
	next := c.Drain(MouseState{})
	if next.Pressed(MoveUp) || next.Pressed(MoveDown) || next.Released(MoveDown) {
		t.Errorf("press/release events leaked into next frame: %+v", next)
	}
	if !next.Held(MoveUp) {
		t.Error("held state should persist into the next frame")
	}
}

func TestCollectorHeldPersistsUntilRelease(t *testing.T) {
	t.Parallel()

	c := NewCollector(testBindings())

	c.Keyboard(KeyA, ModNone, KeyPress)
	_ = c.Drain(MouseState{})

	second := c.Drain(MouseState{})
	if !second.Held(MoveLeft) {
		t.Error("held state should persist across frames")
	}

	c.Keyboard(KeyA, ModNone, KeyRelease)
	third := c.Drain(MouseState{})
	if third.Held(MoveLeft) {
		t.Error("held state should be dropped after release")
	}
	if !third.Released(MoveLeft) {
		t.Error("release should be reported in the release frame")
	}
}

func TestCollectorDuplicatePressesDeduplicated(t *testing.T) {
	t.Parallel()

	c := NewCollector(testBindings())

	c.Keyboard(KeyD, ModNone, KeyPress)
	c.Keyboard(KeyD, ModNone, KeyRepeat)

	frame := c.Drain(MouseState{})
	if !frame.Pressed(MoveRight) {
		t.Error("MoveRight should be pressed")
	}
	if !frame.Held(MoveRight) {
		t.Error("MoveRight should be held")
	}
}

func testBindings() Bindings {
	return NewBindingsBuilder().
		Key(KeyW, ModNone, MoveUp).
		Key(KeyS, ModNone, MoveDown).
		Key(KeyA, ModNone, MoveLeft).
		Key(KeyD, ModNone, MoveRight).
		MustBuild()
}
