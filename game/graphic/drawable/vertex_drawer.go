package drawable

import (
	"context"
	"fmt"
	"game/graphic/shader"
	"game/graphic/textures"
	"game/pkg/logger"
	"game/pkg/str/prepare"
	"log/slog"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/mathgl/mgl32"
)

const (
	positionAttribute = 0
	textureAttribute  = 1

	float32SizeBytes = 4
	uint32SizeBytes  = 4
	floatsPerVec2    = 2
	vec2SizeBytes    = floatsPerVec2 * float32SizeBytes
	vertexSizeBytes  = 2 * vec2SizeBytes

	modelUniform   = "u_model"
	textureSampler = "u_tex"
	textureUnit    = 0
)

type VertexDrawer interface {
	Draw(ctx context.Context, data Drawable, opts DrawOpts) error
	Terminate(ctx context.Context) error
}

type DrawOpts struct {
	Program shader.Program
	Texture textures.Texture
}

type vertexDrawer struct {
	vao           uint32
	vertexBuffer  uint32
	elementBuffer uint32

	vertexCapacity int
	indexCapacity  int
}

func InitializeVertexDrawer(ctx context.Context) (VertexDrawer, error) {
	d := &vertexDrawer{}

	gl.GenVertexArrays(1, &d.vao)
	gl.GenBuffers(1, &d.vertexBuffer)
	gl.GenBuffers(1, &d.elementBuffer)

	gl.BindVertexArray(d.vao)
	defer gl.BindVertexArray(0)

	d.reserve(defaultCanvasBufferSize, defaultCanvasBufferSize*indicesPerVertexHint)

	gl.BindBuffer(gl.ARRAY_BUFFER, d.vertexBuffer)
	gl.VertexAttribPointerWithOffset(positionAttribute, floatsPerVec2, gl.FLOAT, false, vertexSizeBytes, 0)
	gl.EnableVertexAttribArray(positionAttribute)
	gl.VertexAttribPointerWithOffset(textureAttribute, floatsPerVec2, gl.FLOAT, false, vertexSizeBytes, vec2SizeBytes)
	gl.EnableVertexAttribArray(textureAttribute)

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "created vertex drawer",
		logger.Uint32("vertex_array_id", d.vao),
		logger.Uint32("vertex_buffer_id", d.vertexBuffer),
		logger.Uint32("element_buffer_id", d.elementBuffer))

	return d, nil
}

func (d *vertexDrawer) Draw(_ context.Context, data Drawable, opts DrawOpts) error {
	vertices := data.Vertices()
	if len(vertices.Vertices) == 0 || len(vertices.Indexes) == 0 {
		return nil
	}

	if !gl.IsProgram(opts.Program.ID) {
		return fmt.Errorf("%w: %s (%d)", shader.ErrInvalidProgram, opts.Program.Name, opts.Program.ID)
	}

	if !gl.IsTexture(opts.Texture.ID) {
		return fmt.Errorf("%w: %s (%d)", textures.ErrInvalidTexture, opts.Texture.Name, opts.Texture.ID)
	}

	gl.UseProgram(opts.Program.ID)
	if err := d.setUniforms(opts.Program); err != nil {
		return err
	}

	gl.BindVertexArray(d.vao)
	d.upload(vertices)

	applyDrawState(opts.Texture)

	gl.DrawElements(gl.TRIANGLES, int32(len(vertices.Indexes)), gl.UNSIGNED_INT, nil)
	gl.BindVertexArray(0)

	return nil
}

func (d *vertexDrawer) Terminate(ctx context.Context) error {
	gl.DeleteBuffers(1, &d.elementBuffer)
	gl.DeleteBuffers(1, &d.vertexBuffer)
	gl.DeleteVertexArrays(1, &d.vao)

	d.vertexCapacity, d.indexCapacity = 0, 0

	logger.FromCtx(ctx).LogAttrs(ctx, slog.LevelInfo, "vertex drawer terminated",
		logger.Uint32("vertex_array_id", d.vao))

	return nil
}

func (d *vertexDrawer) reserve(vertexCount, indexCount int) {
	if vertexCount <= d.vertexCapacity && indexCount <= d.indexCapacity {
		return
	}

	d.vertexCapacity = max(vertexCount, d.vertexCapacity)
	d.indexCapacity = max(indexCount, d.indexCapacity)

	gl.BindBuffer(gl.ARRAY_BUFFER, d.vertexBuffer)
	gl.BufferData(gl.ARRAY_BUFFER, d.vertexCapacity*vertexSizeBytes, nil, gl.DYNAMIC_DRAW)

	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, d.elementBuffer)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, d.indexCapacity*uint32SizeBytes, nil, gl.DYNAMIC_DRAW)
}

func (d *vertexDrawer) upload(data VertexData) {
	d.reserve(len(data.Vertices), len(data.Indexes))

	gl.BindBuffer(gl.ARRAY_BUFFER, d.vertexBuffer)
	gl.BufferSubData(gl.ARRAY_BUFFER, 0, len(data.Vertices)*vertexSizeBytes, gl.Ptr(data.Vertices))

	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, d.elementBuffer)
	gl.BufferSubData(gl.ELEMENT_ARRAY_BUFFER, 0, len(data.Indexes)*uint32SizeBytes, gl.Ptr(data.Indexes))
}

func (d *vertexDrawer) setUniforms(program shader.Program) error {
	// TODO: cache uniform locations per program ID, GetUniformLocation is called on every Draw
	modelLocation, err := uniformLocation(program, modelUniform)
	if err != nil {
		return err
	}

	textureLocation, err := uniformLocation(program, textureSampler)
	if err != nil {
		return err
	}

	identity := mgl32.Ident4()
	gl.UniformMatrix4fv(modelLocation, 1, false, &identity[0])
	gl.Uniform1i(textureLocation, textureUnit)

	return nil
}

func applyDrawState(texture textures.Texture) {
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.Disable(gl.DEPTH_TEST)
	gl.Disable(gl.CULL_FACE)

	gl.ActiveTexture(gl.TEXTURE0 + textureUnit)
	gl.BindTexture(gl.TEXTURE_2D, texture.ID)
}

func uniformLocation(program shader.Program, name string) (int32, error) {
	location := gl.GetUniformLocation(program.ID, gl.Str(prepare.PrepareCString(name)))
	if location < 0 {
		return 0, fmt.Errorf("%w: %s in program %s", ErrUniformNotFound, name, program.Name)
	}

	return location, nil
}
