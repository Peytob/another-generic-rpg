package telemetry

import (
	"context"
	"sync"

	"github.com/go-gl/gl/v3.3-core/gl"
)

type Telemetry interface {
	About() About
}

type telemetry struct {
	about     About
	aboutOnce sync.Once
}

func InitializeTelemetry(_ context.Context) (Telemetry, error) {
	return &telemetry{}, nil
}

func (t *telemetry) About() About {
	t.aboutOnce.Do(func() {
		t.about = About{
			Name:     gl.GoStr(gl.GetString(gl.VENDOR)),
			Version:  gl.GoStr(gl.GetString(gl.VERSION)),
			Renderer: gl.GoStr(gl.GetString(gl.RENDERER)),
			Major:    queryInteger(gl.MAJOR_VERSION),
			Minor:    queryInteger(gl.MINOR_VERSION),
			Core:     queryInteger(gl.CONTEXT_PROFILE_MASK)&gl.CONTEXT_CORE_PROFILE_BIT != 0,
		}
	})

	return t.about
}

func queryInteger(name uint32) int {
	var value int32

	gl.GetIntegerv(name, &value)

	return int(value)
}
