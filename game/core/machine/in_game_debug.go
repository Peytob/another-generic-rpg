package machine

import (
	"fmt"
	"strings"

	"game/core/network"
	"game/input"
)

func inGameDebugInfo(frame input.Frame, session *network.Session) string {
	mouse := frame.Mouse()

	var held strings.Builder
	for action := input.MoveUp; action <= input.Exit; action++ {
		if frame.Held(action) {
			held.WriteString(action.String())
			held.WriteString(" ")
		}
	}

	return fmt.Sprintf("held: %s| tick: %d, render %.2f| commands: %d| buffered: %d| "+
		"mouse: %.0f, %.0f, in window %t",
		held.String(), session.LatestTick(), session.RenderTick(), session.Sequence(), session.Buffered(), mouse.Position.X(), mouse.Position.Y(), mouse.InWindow)
}
