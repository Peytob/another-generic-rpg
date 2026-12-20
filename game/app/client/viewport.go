package client

import (
	"context"
	"log/slog"
	"math"

	"game/graphic/uniform"
	"game/pkg/logger"

	"github.com/AllenDang/giu"
	"github.com/go-gl/mathgl/mgl32"
)

type viewport struct {
	projectionWidth  int
	projectionHeight int
}

func (v *viewport) apply(ctx context.Context, uniforms uniform.Uniforms) {
	io := giu.Context.IO()
	size, scale := io.DisplaySize(), io.DisplayFramebufferScale()
	width := int(math.Round(float64(size.X * scale.X)))
	height := int(math.Round(float64(size.Y * scale.Y)))
	if width <= 0 || height <= 0 || (width == v.projectionWidth && height == v.projectionHeight) {
		return
	}

	v.projectionWidth, v.projectionHeight = width, height

	proj := mgl32.Ortho2D(0, float32(width), float32(height), 0)
	if err := uniforms.ProjectionMatrix(proj); err != nil {
		logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "failed to set uniform projection", logger.Error(err))
	}
}
