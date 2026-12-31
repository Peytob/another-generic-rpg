package graphic

import (
	"context"
	"errors"
	"fmt"
	"game/graphic/drawable"
	"game/graphic/shader"
	"game/graphic/telemetry"
	"game/graphic/textures"
	"game/graphic/uniform"
	"game/pkg/files"
	"game/pkg/logger"
	"log/slog"

	"github.com/go-gl/mathgl/mgl32"
)

type repositories struct {
	shader       *shader.Repository
	program      *shader.ProgramRepository
	uniformBlock *uniform.BlockRepository
	texture      *textures.Repository
}

type Graphic struct {
	repositories repositories

	viewport  mgl32.Vec2
	telemetry telemetry.Telemetry
	shader    shader.Service
	uniform   uniform.Service
	textures  textures.Service
	drawer    drawable.VertexDrawer
	loader    *Loader
}

type Opts struct {
}

func Initialize(ctx context.Context, _ Opts) (*Graphic, error) {
	ctx = logger.WithLogValue(ctx, slog.String("svc", "graphic_initialization"))
	var err error
	g := &Graphic{}

	g.repositories = repositories{}
	g.repositories.shader = shader.NewShaderRepository()
	g.repositories.program = shader.NewProgramRepository()
	g.repositories.uniformBlock = uniform.NewUniformBlockRepository()
	g.repositories.texture = textures.NewTextureRepository()

	g.telemetry, err = telemetry.InitializeTelemetry(ctx)
	if err != nil {
		return nil, fmt.Errorf("telemetry initialize: %w", err)
	}

	g.shader, err = shader.InitializeShaders(ctx, g.repositories.shader, g.repositories.program)
	if err != nil {
		return nil, g.rollback(ctx, fmt.Errorf("shader initialization: %w", err))
	}

	g.uniform, err = uniform.InitializeUniforms(ctx, g.repositories.uniformBlock)
	if err != nil {
		return nil, g.rollback(ctx, fmt.Errorf("uniform initialization: %w", err))
	}

	g.textures, err = textures.InitializeTextures(ctx, g.repositories.texture)
	if err != nil {
		return nil, g.rollback(ctx, fmt.Errorf("textures initialization: %w", err))
	}

	g.drawer, err = drawable.InitializeVertexDrawer(ctx)
	if err != nil {
		return nil, g.rollback(ctx, fmt.Errorf("vertex drawer initialization: %w", err))
	}

	g.loader = newLoader(g.shader, g.uniform, g.textures, files.NewLoader(assetsDir))

	return g, nil
}

func (g *Graphic) Telemetry() telemetry.Telemetry {
	return g.telemetry
}

func (g *Graphic) Shader() shader.Service {
	return g.shader
}

func (g *Graphic) Drawer() drawable.VertexDrawer {
	return g.drawer
}

func (g *Graphic) Terminate(ctx context.Context) error {
	ctx = logger.WithLogValue(ctx, slog.String("svc", "graphic_termination"))
	var joinedErr error

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "terminating graphic")

	if g.drawer != nil {
		joinedErr = errors.Join(joinedErr, g.drawer.Terminate(ctx))
	}

	if g.shader != nil {
		joinedErr = errors.Join(joinedErr, g.terminateShaders(ctx))
	}

	if g.uniform != nil {
		joinedErr = errors.Join(joinedErr, g.terminateUniforms(ctx))
	}

	if g.textures != nil {
		joinedErr = errors.Join(joinedErr, g.terminateTextures(ctx))
	}

	return joinedErr
}

func (g *Graphic) Uniform() uniform.Service {
	return g.uniform
}

func (g *Graphic) Textures() textures.Service {
	return g.textures
}

func (g *Graphic) Loader() *Loader {
	return g.loader
}

func (g *Graphic) terminateShaders(ctx context.Context) error {
	var joinedErr error

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "terminating shader programs")
	for _, program := range g.shader.ProgramArray() {
		err := g.shader.DeleteProgram(ctx, program)
		if err != nil {
			logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "shader program delete", logger.Error(err))
			joinedErr = errors.Join(joinedErr, err)
		}
	}

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "terminating shaders")
	for _, shaderObj := range g.shader.ShaderArray() {
		err := g.shader.DeleteShader(ctx, shaderObj)
		if err != nil {
			logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "shader delete", logger.Error(err))
			joinedErr = errors.Join(joinedErr, err)
		}
	}

	return joinedErr
}

func (g *Graphic) terminateUniforms(ctx context.Context) error {
	var joinedErr error

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "terminating uniform blocks")
	for _, block := range g.uniform.BlockArray() {
		err := g.uniform.DeleteBlock(ctx, block)
		if err != nil {
			logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "uniform block delete", logger.Error(err))
			joinedErr = errors.Join(joinedErr, err)
		}
	}

	return joinedErr
}

func (g *Graphic) terminateTextures(ctx context.Context) error {
	var joinedErr error

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "terminating textures")
	for _, texture := range g.textures.TextureArray() {
		err := g.textures.DeleteTexture(ctx, texture)
		if err != nil {
			logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelError, "texture delete", logger.Error(err))
			joinedErr = errors.Join(joinedErr, err)
		}
	}

	return joinedErr
}

func (g *Graphic) rollback(ctx context.Context, cause error) error {
	if err := g.Terminate(ctx); err != nil {
		return errors.Join(cause, err)
	}

	return cause
}
