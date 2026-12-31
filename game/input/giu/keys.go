package giu

import (
	"maps"

	"game/input"

	"github.com/AllenDang/giu"
)

const supportedMods = input.ModShift | input.ModControl | input.ModAlt | input.ModSuper

func newKeymap() map[giu.Key]input.Key {
	keys := map[giu.Key]input.Key{
		giu.KeyUnknown: input.KeyUnknown,
	}

	maps.Copy(keys, letterKeys())
	maps.Copy(keys, digitKeys())
	maps.Copy(keys, functionKeys())
	maps.Copy(keys, navigationKeys())
	maps.Copy(keys, controlKeys())
	maps.Copy(keys, modifierKeys())

	return keys
}

func letterKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.KeyA: input.KeyA,
		giu.KeyB: input.KeyB,
		giu.KeyC: input.KeyC,
		giu.KeyD: input.KeyD,
		giu.KeyE: input.KeyE,
		giu.KeyF: input.KeyF,
		giu.KeyG: input.KeyG,
		giu.KeyH: input.KeyH,
		giu.KeyI: input.KeyI,
		giu.KeyJ: input.KeyJ,
		giu.KeyK: input.KeyK,
		giu.KeyL: input.KeyL,
		giu.KeyM: input.KeyM,
		giu.KeyN: input.KeyN,
		giu.KeyO: input.KeyO,
		giu.KeyP: input.KeyP,
		giu.KeyQ: input.KeyQ,
		giu.KeyR: input.KeyR,
		giu.KeyS: input.KeyS,
		giu.KeyT: input.KeyT,
		giu.KeyU: input.KeyU,
		giu.KeyV: input.KeyV,
		giu.KeyW: input.KeyW,
		giu.KeyX: input.KeyX,
		giu.KeyY: input.KeyY,
		giu.KeyZ: input.KeyZ,
	}
}

func digitKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.Key0: input.Key0,
		giu.Key1: input.Key1,
		giu.Key2: input.Key2,
		giu.Key3: input.Key3,
		giu.Key4: input.Key4,
		giu.Key5: input.Key5,
		giu.Key6: input.Key6,
		giu.Key7: input.Key7,
		giu.Key8: input.Key8,
		giu.Key9: input.Key9,
	}
}

func functionKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.KeyF1:  input.KeyF1,
		giu.KeyF2:  input.KeyF2,
		giu.KeyF3:  input.KeyF3,
		giu.KeyF4:  input.KeyF4,
		giu.KeyF5:  input.KeyF5,
		giu.KeyF6:  input.KeyF6,
		giu.KeyF7:  input.KeyF7,
		giu.KeyF8:  input.KeyF8,
		giu.KeyF9:  input.KeyF9,
		giu.KeyF10: input.KeyF10,
		giu.KeyF11: input.KeyF11,
		giu.KeyF12: input.KeyF12,
	}
}

func navigationKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.KeyUp:       input.KeyUp,
		giu.KeyDown:     input.KeyDown,
		giu.KeyLeft:     input.KeyLeft,
		giu.KeyRight:    input.KeyRight,
		giu.KeyInsert:   input.KeyInsert,
		giu.KeyDelete:   input.KeyDelete,
		giu.KeyHome:     input.KeyHome,
		giu.KeyEnd:      input.KeyEnd,
		giu.KeyPageUp:   input.KeyPageUp,
		giu.KeyPageDown: input.KeyPageDown,
	}
}

func controlKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.KeyEnter:     input.KeyEnter,
		giu.KeySpace:     input.KeySpace,
		giu.KeyTab:       input.KeyTab,
		giu.KeyBackspace: input.KeyBackspace,
		giu.KeyEscape:    input.KeyEscape,
	}
}

func modifierKeys() map[giu.Key]input.Key {
	return map[giu.Key]input.Key{
		giu.KeyLeftShift:    input.KeyLeftShift,
		giu.KeyLeftControl:  input.KeyLeftControl,
		giu.KeyLeftAlt:      input.KeyLeftAlt,
		giu.KeyLeftSuper:    input.KeyLeftSuper,
		giu.KeyRightShift:   input.KeyRightShift,
		giu.KeyRightControl: input.KeyRightControl,
		giu.KeyRightAlt:     input.KeyRightAlt,
		giu.KeyRightSuper:   input.KeyRightSuper,
	}
}

func fromGiuAction(action giu.Action) input.KeyAction {
	switch action {
	case giu.Release:
		return input.KeyRelease
	case giu.Press:
		return input.KeyPress
	case giu.Repeat:
		return input.KeyRepeat
	default:
		return input.KeyPress
	}
}

func fromGiuMods(mods giu.Modifier) input.Modifier {
	return input.Modifier(mods) & supportedMods
}
