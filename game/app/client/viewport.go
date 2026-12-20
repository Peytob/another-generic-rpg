package client

import (
	"context"
	"log/slog"

	"game/graphic/uniform"
	"game/pkg/logger"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

type viewport struct {
	windowWidth      int
	windowHeight     int
	projectionWidth  int
	projectionHeight int
}

func newViewport(width, height int) viewport {
	return viewport{
		windowWidth:  width,
		windowHeight: height,
	}
}

func (v *viewport) resize(width, height int) {
	v.windowWidth, v.windowHeight = width, height
}

func (v *viewport) apply(ctx context.Context, uniforms uniform.Uniforms) {
	scaleX, scaleY := giu.Context.Backend().ContentScale()
	width := int(float32(v.windowWidth) * scaleX)
	height := int(float32(v.windowHeight) * scaleY)
	if width == v.projectionWidth && height == v.projectionHeight {
		return
	}

	v.projectionWidth, v.projectionHeight = width, height

	proj := mgl32.Ortho2D(0, float32(width), float32(height), 0)
	if err := uniforms.ProjectionMatrix(proj); err != nil {
		logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "failed to set uniform projection", logger.Error(err))
	}
}
