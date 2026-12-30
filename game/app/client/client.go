package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"

	"game/config"
	"game/core/loop"
	"game/core/machine"
	"game/core/network"
	"game/core/network/local"
	"game/graphic"
	"game/graphic/camera"
	"game/graphic/telemetry"
	inputgiu "game/input/giu"
	"game/pkg/fsm"
	"game/pkg/logger"

	"github.com/AllenDang/giu"
	"github.com/go-gl/gl/v3.3-core/gl"
)

const (
	minGLMajor = 3
	minGLMinor = 3
)

type Client struct {
	cfg     config.ClientConfiguration
	window  *giu.MasterWindow
	input   *inputgiu.Source
	clock   loop.FrameClock
	session *network.Session
	camera  *camera.Camera

	graphic *graphic.Graphic
	machine machine.Machine

	started        bool
	closeRequested atomic.Bool
	err            error
}

func InitializeClient(ctx context.Context, cfg config.ClientConfiguration) (*Client, error) {
	if cfg.Window == nil {
		return nil, ErrWindowConfigIsNil
	}

	clock, err := loop.NewFrameClock()
	if err != nil {
		return nil, fmt.Errorf("frame clock: %w", err)
	}

	wnd := newWindow(*cfg.Window)
	source, err := inputgiu.InitializeSource(ctx, wnd, defaultBindings())
	if err != nil {
		return nil, fmt.Errorf("input source: %w", err)
	}

	link, err := local.InitializeLink(ctx)
	if err != nil {
		return nil, fmt.Errorf("local link: %w", err)
	}

	session, err := network.NewSession(link, local.PlayerID)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("network session: %w", err), link.Terminate(ctx))
	}

	return &Client{
		cfg:     cfg,
		window:  wnd,
		input:   source,
		clock:   clock,
		session: session,
		camera:  camera.NewCamera(),
	}, nil
}

func MustInitializeClient(ctx context.Context, cfg config.ClientConfiguration) *Client {
	c, err := InitializeClient(ctx, cfg)
	if err != nil {
		panic("failed to initialize client: " + err.Error())
	}

	return c
}

func (c *Client) Run(ctx context.Context) error {
	c.window.SetCloseCallback(c.onWindowClose)
	go func() {
		<-ctx.Done()

		c.closeRequested.Store(true)
	}()

	c.window.Run(func() {
		c.frame(ctx)
	})

	return c.err
}

func (c *Client) frame(ctx context.Context) {
	if !c.started {
		c.start(ctx)
	} else if !c.ending() {
		c.update(ctx)
	}

	if c.ending() {
		c.shutdown(ctx)
	}
}

func (c *Client) start(ctx context.Context) {
	c.started = true

	g, err := c.initialize(ctx)
	if err != nil {
		c.fail(ctx, err)
		return
	}

	c.graphic = g
	c.machine = c.buildMachine()
	c.dumpRunningInfo(ctx)
}

func (c *Client) initialize(ctx context.Context) (*graphic.Graphic, error) {
	if err := gl.Init(); err != nil {
		return nil, fmt.Errorf("opengl init: %w", err)
	}

	t, err := telemetry.InitializeTelemetry(ctx)
	if err != nil {
		return nil, fmt.Errorf("telemetry init: %w", err)
	}

	about := t.About()
	if !about.AtLeast(minGLMajor, minGLMinor) {
		return nil, fmt.Errorf("%w: %d.%d, core %t", ErrUnsupportedContext, about.Major, about.Minor, about.Core)
	}

	if err := applyFrameLimit(c.window, *c.cfg.Window); err != nil {
		return nil, fmt.Errorf("frame limit: %w", err)
	}

	g, err := graphic.Initialize(ctx, graphic.Opts{})
	if err != nil {
		return nil, fmt.Errorf("graphic init: %w", err)
	}

	return g, nil
}

func (c *Client) update(ctx context.Context) {
	dt := c.clock.Delta()

	width, height := framebufferSize()
	if err := c.graphic.SetViewport(width, height); err != nil {
		c.fail(ctx, fmt.Errorf("viewport %dx%d: %w", width, height, err))
		return
	}

	state := c.machine.State()
	frame := machine.Frame{
		Dt:       dt,
		Input:    c.input.Frame(),
		Viewport: c.graphic.Viewport(),
	}

	ev, err := state.Tick(ctx, frame)
	if err != nil {
		c.fail(ctx, fmt.Errorf("state %q update: %w", state.Identifier(), err))
		return
	}

	if ev != machine.NoEvent {
		if err := c.transition(ctx, ev); err != nil {
			c.fail(ctx, err)
			return
		}
	}

	c.present(ctx, frame)
}

func (c *Client) present(ctx context.Context, frame machine.Frame) {
	if !c.machine.IsRunning() {
		return
	}

	state := c.machine.State()

	if err := state.Draw(ctx); err != nil {
		c.fail(ctx, fmt.Errorf("state %q draw: %w", state.Identifier(), err))
		return
	}

	state.UI(ctx, frame)
}

func (c *Client) shutdown(ctx context.Context) {
	if c.machine != nil && c.machine.IsRunning() {
		if err := c.transition(ctx, machine.StoppedEvent); err != nil && !errors.Is(err, fsm.ErrMachineNotRunning) {
			c.fail(ctx, err)
		}
	}

	if c.session != nil {
		if err := c.session.Terminate(ctx); err != nil {
			c.fail(ctx, fmt.Errorf("session termination: %w", err))
		}
	}

	if c.graphic != nil {
		if err := c.graphic.Terminate(ctx); err != nil {
			c.fail(ctx, fmt.Errorf("graphic termination: %w", err))
		}
		c.graphic = nil
	}

	c.window.Close()
}

func (c *Client) ending() bool {
	if c.err != nil || c.closeRequested.Load() {
		return true
	}

	return c.machine != nil && !c.machine.IsRunning()
}

func (c *Client) fail(ctx context.Context, err error) {
	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "client failed", logger.Error(err))

	c.err = errors.Join(c.err, err)
}

func (c *Client) transition(ctx context.Context, ev machine.Event) error {
	current := c.machine.State()

	logger.FromCtx(ctx).LogAttrs(
		ctx,
		slog.LevelDebug,
		"transitioning machine",
		slog.Int("event", int(ev)),
		slog.String("current_state", string(current.Identifier())))

	if err := c.machine.Event(ev); err != nil {
		return fmt.Errorf("fsm event %d: %w", ev, err)
	}

	next := c.machine.State()

	if err := current.OnExit(ctx); err != nil {
		return fmt.Errorf("state %q onExit: %w", current.Identifier(), err)
	}

	if c.machine.IsRunning() {
		if err := next.OnEnter(ctx); err != nil {
			return fmt.Errorf("state %q onEnter: %w", next.Identifier(), err)
		}
	}

	logger.FromCtx(ctx).LogAttrs(
		ctx,
		slog.LevelInfo,
		"transition performed",
		slog.Int("event", int(ev)),
		slog.String("previous_state", string(current.Identifier())),
		slog.String("new_state", string(next.Identifier())),
		slog.Bool("is_machine_running", c.machine.IsRunning()))

	return nil
}

func (c *Client) dumpRunningInfo(ctx context.Context) {
	about := c.graphic.Telemetry().About()
	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "running with graphic",
		slog.String("name", about.Name),
		slog.String("version", about.Version),
		slog.String("renderer", about.Renderer),
		slog.Int("major", about.Major),
		slog.Int("minor", about.Minor),
		slog.Bool("core", about.Core))
}

func (c *Client) onWindowClose() bool {
	c.closeRequested.Store(true)

	return false
}
