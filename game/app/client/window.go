package client

import (
	"fmt"
	"math"

	"game/config"

	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/giu"
)

const (
	windowTitle = "window"

	vsyncTargetFPS = 1000
)

func newWindow(cfg config.WindowConfiguration) *giu.MasterWindow {
	var flags giu.MasterWindowFlags
	if !cfg.Resizable {
		flags |= giu.MasterWindowFlagsNotResizable
	}

	wnd := giu.NewMasterWindow(windowTitle, cfg.Width, cfg.Height, flags)
	wnd.SetTargetFPS(cfg.FPSLimit)

	return wnd
}

func applyFrameLimit(wnd *giu.MasterWindow, cfg config.WindowConfiguration) error {
	interval := glfwbackend.GLFWSwapIntervalImmediate
	if cfg.VSync {
		interval = glfwbackend.GLFWSwapIntervalVsync
		wnd.SetTargetFPS(vsyncTargetFPS)
	}

	backend, ok := giu.Context.Backend().(*giu.GLFWBackend)
	if !ok {
		return ErrUnexpectedBackend
	}

	if err := backend.GLFWBackend.SetSwapInterval(interval); err != nil {
		return fmt.Errorf("swap interval: %w", err)
	}

	return nil
}

func framebufferSize() (int, int) {
	io := giu.Context.IO()
	size, scale := io.DisplaySize(), io.DisplayFramebufferScale()

	return int(math.Round(float64(size.X * scale.X))), int(math.Round(float64(size.Y * scale.Y)))
}
