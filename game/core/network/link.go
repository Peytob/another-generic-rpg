package network

import (
	"context"

	"game/gameplay/protocol"
)

// Link is the client end of the client-server boundary. Implementations are non-blocking and
// must be used only from the frame goroutine.
type Link interface {
	Send(ctx context.Context, command protocol.Command) error
	Receive(ctx context.Context) ([]protocol.Snapshot, error)
	Terminate(ctx context.Context) error
}
