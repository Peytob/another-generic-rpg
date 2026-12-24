package input

type Collector struct {
	bindings Bindings

	keys    map[Key]Action
	buttons map[MouseButton]Action
	held    map[Action]int

	pressed  actionSet
	released actionSet
	down     MouseButton
}

func NewCollector(bindings Bindings) *Collector {
	return &Collector{
		bindings: bindings,
		keys:     make(map[Key]Action),
		buttons:  make(map[MouseButton]Action),
		held:     make(map[Action]int),
	}
}

func (c *Collector) Keyboard(key Key, mods Modifier, action KeyAction) {
	switch action {
	case KeyPress, KeyRepeat:
		c.keyPress(key, mods)
	case KeyRelease:
		c.keyRelease(key)
	}
}

func (c *Collector) Drain(mouse MouseState) Frame {
	state := c.pollMouse(mouse)

	frame := Frame{
		pressed:  c.pressed,
		released: c.released,
		held:     c.heldActions(),
		mouse:    state,
	}

	c.pressed, c.released = 0, 0

	return frame
}

func (c *Collector) keyPress(key Key, mods Modifier) {
	if _, down := c.keys[key]; down {
		return
	}

	action, ok := c.bindings.Keyboard.Action(key, mods)
	if !ok {
		return
	}

	c.keys[key] = action
	c.hold(action)
}

func (c *Collector) keyRelease(key Key) {
	action, down := c.keys[key]
	if !down {
		return
	}

	delete(c.keys, key)
	c.unhold(action)
}

func (c *Collector) pollMouse(mouse MouseState) Mouse {
	state := Mouse{
		Position: mouse.Position,
		Delta:    mouse.Delta,
		Wheel:    mouse.Wheel,
		InWindow: mouse.InWindow,
		pressed:  mouse.Buttons &^ c.down,
		released: c.down &^ mouse.Buttons,
		held:     mouse.Buttons,
	}

	for button := ButtonLeft; button <= Button5; button <<= 1 {
		if state.pressed&button != 0 {
			c.buttonPress(button, mouse.Modifiers)
		}

		if state.released&button != 0 {
			c.buttonRelease(button)
		}
	}

	c.down = mouse.Buttons

	return state
}

func (c *Collector) buttonPress(button MouseButton, mods Modifier) {
	action, ok := c.bindings.Mouse.Action(button, mods)
	if !ok {
		return
	}

	c.buttons[button] = action
	c.hold(action)
}

func (c *Collector) buttonRelease(button MouseButton) {
	action, down := c.buttons[button]
	if !down {
		return
	}

	delete(c.buttons, button)
	c.unhold(action)
}

func (c *Collector) hold(action Action) {
	c.held[action]++

	if c.held[action] == 1 {
		c.pressed |= actionSet(1 << action)
	}
}

func (c *Collector) unhold(action Action) {
	if c.held[action] > 1 {
		c.held[action]--

		return
	}

	delete(c.held, action)
	c.released |= actionSet(1 << action)
}

func (c *Collector) heldActions() actionSet {
	var held actionSet

	for action := range c.held {
		held |= actionSet(1 << action)
	}

	return held
}
