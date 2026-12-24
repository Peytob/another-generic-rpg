package input

type BindingsBuilder interface {
	Key(key Key, mods Modifier, action Action) BindingsBuilder
	Button(button MouseButton, mods Modifier, action Action) BindingsBuilder

	// Build returns built bindings. Possible error causes is:
	// Binding duplicates another binding of the same key or button
	Build() (Bindings, error)

	// MustBuild Build with panic on error
	MustBuild() Bindings
}

type bindingsBuilder struct {
	keyboard KeyboardBindings
	mouse    MouseBindings
}

func NewBindingsBuilder() BindingsBuilder {
	return &bindingsBuilder{
		keyboard: newBindings[Key, Modifier](),
		mouse:    newBindings[MouseButton, Modifier](),
	}
}

func (b *bindingsBuilder) Key(key Key, mods Modifier, action Action) BindingsBuilder {
	b.keyboard.add(key, mods, action)

	return b
}

func (b *bindingsBuilder) Button(button MouseButton, mods Modifier, action Action) BindingsBuilder {
	b.mouse.add(button, mods, action)

	return b
}

func (b *bindingsBuilder) Build() (Bindings, error) {
	if err := b.keyboard.validate(); err != nil {
		return Bindings{}, err
	}

	if err := b.mouse.validate(); err != nil {
		return Bindings{}, err
	}

	return Bindings{Keyboard: b.keyboard.clone(), Mouse: b.mouse.clone()}, nil
}

func (b *bindingsBuilder) MustBuild() Bindings {
	res, err := b.Build()

	if err != nil {
		panic("failed to build bindings: " + err.Error())
	}

	return res
}
