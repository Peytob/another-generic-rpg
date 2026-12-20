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
	"game/graphic"
	"game/graphic/telemetry"
	"game/input"
	"game/pkg/fsm"
	"game/pkg/logger"

	"github.com/AllenDang/giu"
	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	minGLMajor = 3
	minGLMinor = 3
)

type Client struct {
	cfg    config.ClientConfiguration
	window *giu.MasterWindow
	clock  loop.FrameClock

	graphic *graphic.Graphic
	machine machine.Machine

	started        bool
	closeRequested atomic.Bool
	err            error

	windowWidth      int
	windowHeight     int
	projectionWidth  int
	projectionHeight int
}

func (c *Client) Run(ctx context.Context) error {
	c.windowWidth, c.windowHeight = c.window.GetSize()
	c.window.SetSizeChangeCallback(c.onWindowSizeChanged)
	c.window.SetCloseCallback(c.onWindowClose)
	go c.watchContext(ctx)

	c.window.Run(func() {
		c.frame(ctx)
	})

	return c.err
}

func (c *Client) Terminate(ctx context.Context) error {
	ctx = logger.WithLogValue(ctx, slog.String("svc", "client_termination"))
	logger.FromCtx(ctx).Info("terminating client")

	return nil
}

func (c *Client) frame(ctx context.Context) {
	if !c.started {
		c.start(ctx)
	} else if c.err == nil && !c.closeRequested.Load() {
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
	c.applyProjection(ctx)

	state := c.machine.State()
	frame := machine.Frame{
		Dt:    dt,
		Input: input.Frame{},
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

	c.present(ctx)
}

func (c *Client) present(ctx context.Context) {
	if !c.machine.IsRunning() {
		return
	}

	state := c.machine.State()

	if err := state.Draw(ctx); err != nil {
		c.fail(ctx, fmt.Errorf("state %q draw: %w", state.Identifier(), err))
		return
	}

	state.UI(ctx)
}

func (c *Client) shutdown(ctx context.Context) {
	if c.machine != nil && c.machine.IsRunning() {
		if err := c.transition(ctx, machine.StoppedEvent); err != nil && !errors.Is(err, fsm.ErrMachineNotRunning) {
			c.fail(ctx, err)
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

func (c *Client) applyProjection(ctx context.Context) {
	scaleX, scaleY := giu.Context.Backend().ContentScale()
	width := int(float32(c.windowWidth) * scaleX)
	height := int(float32(c.windowHeight) * scaleY)
	if width == c.projectionWidth && height == c.projectionHeight {
		return
	}

	c.projectionWidth, c.projectionHeight = width, height

	proj := mgl32.Ortho2D(0, float32(width), float32(height), 0)
	if err := c.graphic.Uniform().Uniforms().ProjectionMatrix(proj); err != nil {
		logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "failed to set uniform projection", logger.Error(err))
	}
}

func (c *Client) buildMachine() machine.Machine {
	initState := machine.NewInitState()
	stoppedState := machine.NewStoppedState()

	inGameState := machine.NewInGameState()
	resourcesLoadingState := machine.NewResourcesLoadingState()

	return machine.NewBuilder().
		BuildState(initState).
		Transition(machine.InitializedEvent, machine.ResourcesLoadingStateIdentifier).
		Build().
		BuildState(resourcesLoadingState).
		Transition(machine.ResourcesLoadedEvent, machine.InGameStateIdentifier).
		Build().
		BuildState(stoppedState).Build().
		BuildState(inGameState).Build().
		InitialState(initState.Identifier()).
		FinalStates(stoppedState.Identifier()).
		GlobalTransitions(machine.Transitions{
			machine.StoppedEvent: stoppedState.Identifier(),
		}).
		MustBuild()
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

func (c *Client) onWindowSizeChanged(width, height int) {
	c.windowWidth, c.windowHeight = width, height
}

func (c *Client) onWindowClose() bool {
	c.closeRequested.Store(true)

	return false
}

func (c *Client) watchContext(ctx context.Context) {
	<-ctx.Done()

	c.closeRequested.Store(true)
}
