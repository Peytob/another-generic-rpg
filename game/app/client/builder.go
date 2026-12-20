package client

import (
	"fmt"

	"game/config"
	"game/core/loop"
)

type Builder struct {
	cfg config.ClientConfiguration
}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) Config(cfg config.ClientConfiguration) *Builder {
	b.cfg = cfg
	return b
}

func (b *Builder) Build() (*Client, error) {
	if b.cfg.Window == nil {
		return nil, ErrWindowConfigIsNil
	}

	clock, err := loop.NewFrameClock(b.clockOptions()...)
	if err != nil {
		return nil, fmt.Errorf("frame clock: %w", err)
	}

	return &Client{
		cfg:    b.cfg,
		window: newWindow(*b.cfg.Window),
		clock:  clock,
	}, nil
}

func (b *Builder) MustBuild() *Client {
	cl, err := b.Build()
	if err != nil {
		panic("failed to build client: " + err.Error())
	}

	return cl
}

func (b *Builder) clockOptions() []loop.Option {
	if b.cfg.Loop.MaxDelta <= 0 {
		return nil
	}

	return []loop.Option{loop.WithMaxDelta(b.cfg.Loop.MaxDelta)}
}
