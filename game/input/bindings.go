package input

import (
	"fmt"
	"math/bits"
	"slices"
)

type entry[M ~int] struct {
	mods   M
	action Action
}

type bindings[K comparable, M ~int] struct {
	entries map[K][]entry[M]
}

type (
	KeyboardBindings = bindings[Key, Modifier]
	MouseBindings    = bindings[MouseButton, Modifier]
)

type Bindings struct {
	Keyboard KeyboardBindings
	Mouse    MouseBindings
}

// Action returns the action of the most specific binding: a binding matches when all its
// modifiers are held, of all matches the one with the most modifiers wins.
func (b bindings[K, M]) Action(k K, mods M) (Action, bool) {
	var (
		best  entry[M]
		found bool
	)

	for _, e := range b.entries[k] {
		if mods&e.mods != e.mods {
			continue
		}

		if !found || bits.OnesCount64(uint64(e.mods)) > bits.OnesCount64(uint64(best.mods)) {
			best, found = e, true
		}
	}

	return best.action, found
}

func (b bindings[K, M]) add(k K, mods M, action Action) {
	b.entries[k] = append(b.entries[k], entry[M]{mods: mods, action: action})
}

func (b bindings[K, M]) clone() bindings[K, M] {
	entries := make(map[K][]entry[M], len(b.entries))
	for k, list := range b.entries {
		entries[k] = slices.Clone(list)
	}

	return bindings[K, M]{entries: entries}
}

func (b bindings[K, M]) validate() error {
	for k, entries := range b.entries {
		for i, e := range entries {
			for _, other := range entries[:i] {
				if other.mods == e.mods {
					return fmt.Errorf("%w: %v with mods %d", ErrDuplicateBinding, k, e.mods)
				}
			}
		}
	}

	return nil
}

func newBindings[K comparable, M ~int]() bindings[K, M] {
	return bindings[K, M]{entries: make(map[K][]entry[M])}
}
