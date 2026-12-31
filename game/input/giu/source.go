package giu

import (
	"context"
	"math"

	"game/input"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

const invalidMouseCoord = -math.MaxFloat32

type Source struct {
	window    *giu.MasterWindow
	keys      map[giu.Key]input.Key
	collector *input.Collector
}

func InitializeSource(_ context.Context, wnd *giu.MasterWindow, bindings input.Bindings) (*Source, error) {
	if wnd == nil {
		return nil, ErrWindowIsNil
	}

	s := &Source{
		window:    wnd,
		keys:      newKeymap(),
		collector: input.NewCollector(bindings),
	}

	wnd.SetAdditionalInputHandlerCallback(s.keyboard)

	return s, nil
}

func (s *Source) Frame() input.Frame {
	return s.collector.Drain(s.mouseState())
}

func (s *Source) keyboard(key giu.Key, mods giu.Modifier, action giu.Action) {
	s.collector.Keyboard(s.keys[key], fromGiuMods(mods), fromGiuAction(action))
}

func (s *Source) mouseState() input.MouseState {
	io := giu.Context.IO()
	pos, delta := io.MousePos(), io.MouseDelta()
	wx, wy := s.window.GetPos()

	state := input.MouseState{
		Position:  mgl32.Vec2{pos.X - float32(wx), pos.Y - float32(wy)},
		Delta:     mgl32.Vec2{delta.X, delta.Y},
		Wheel:     io.MouseWheel(),
		InWindow:  pos.X != invalidMouseCoord && pos.Y != invalidMouseCoord,
		Buttons:   ioButtons(io.MouseDown()),
		Modifiers: ioModifiers(io.KeyCtrl(), io.KeyShift(), io.KeyAlt(), io.KeySuper()),
	}

	if !state.InWindow {
		state.Position = mgl32.Vec2{}
	}

	return state
}

func ioButtons(down [5]bool) input.MouseButton {
	var buttons input.MouseButton

	for i, pressed := range down {
		if pressed {
			buttons |= input.ButtonLeft << i
		}
	}

	return buttons
}

func ioModifiers(ctrl, shift, alt, super bool) input.Modifier {
	var mods input.Modifier

	if ctrl {
		mods |= input.ModControl
	}

	if shift {
		mods |= input.ModShift
	}

	if alt {
		mods |= input.ModAlt
	}

	if super {
		mods |= input.ModSuper
	}

	return mods
}
