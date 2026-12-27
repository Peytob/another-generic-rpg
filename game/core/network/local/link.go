package local

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"game/core/loop"
	"game/core/network"
	"game/gameplay/protocol"
	"game/gameplay/world"
	"game/pkg/logger"

	"github.com/go-gl/mathgl/mgl32"
)

const (
	PlayerID = protocol.EntityID(1)

	commandsCapacity  = 16
	snapshotsCapacity = 16
)

type link struct {
	commands  chan protocol.Command
	snapshots chan protocol.Snapshot
	command   protocol.Command

	stop chan struct{}
	done chan struct{}
	once sync.Once
}

func InitializeLink(ctx context.Context) (network.Link, error) {
	fixed, err := loop.NewFixed(protocol.Tick)
	if err != nil {
		return nil, fmt.Errorf("fixed: %w", err)
	}

	w := world.NewWorld(nil)
	if err := w.Spawn(PlayerID, mgl32.Vec2{}); err != nil {
		return nil, fmt.Errorf("player spawn: %w", err)
	}

	l := &link{
		commands:  make(chan protocol.Command, commandsCapacity),
		snapshots: make(chan protocol.Snapshot, snapshotsCapacity),
		stop:      make(chan struct{}),
		done:      make(chan struct{}),
	}

	go l.run(ctx, fixed, w)

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "local link started", slog.Duration("tick", protocol.Tick))

	return l, nil
}

func (l *link) Send(_ context.Context, command protocol.Command) error {
	if l.terminated() {
		return network.ErrLinkTerminated
	}

	replaceOldest(l.commands, command)

	return nil
}

func (l *link) Receive(_ context.Context) ([]protocol.Snapshot, error) {
	if l.terminated() {
		return nil, network.ErrLinkTerminated
	}

	var snapshots []protocol.Snapshot
	for {
		select {
		case snapshot := <-l.snapshots:
			snapshots = append(snapshots, snapshot)
		default:
			return snapshots, nil
		}
	}
}

func (l *link) Terminate(_ context.Context) error {
	l.once.Do(func() { close(l.stop) })
	<-l.done

	return nil
}

func (l *link) terminated() bool {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

func (l *link) run(ctx context.Context, fixed loop.Fixed, w *world.World) {
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	defer close(l.done)

	go func() {
		<-l.stop
		cancel()
	}()

	err := loop.RunFixed(runCtx, fixed, func(context.Context) error {
		l.step(runCtx, w)
		return nil
	})
	if err != nil {
		logger.FromCtx(runCtx).LogAttrs(runCtx, slog.LevelError, "local link failed", logger.Error(err))
		return
	}

	logger.FromCtx(runCtx).LogAttrs(runCtx, slog.LevelInfo, "local link stopped")
}

func (l *link) step(ctx context.Context, w *world.World) {
	snapshot := w.Step(PlayerID, l.latestCommand())

	if replaceOldest(l.snapshots, snapshot) {
		logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelWarn, "local link dropped snapshot",
			slog.Uint64("tick", snapshot.Tick))
	}
}

func (l *link) latestCommand() protocol.Command {
	for {
		select {
		case l.command = <-l.commands:
		default:
			return l.command
		}
	}
}
