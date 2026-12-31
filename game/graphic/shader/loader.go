package shader

import (
	"context"
	"fmt"
	"path"

	"game/core/loader"
	"game/pkg/files"
)

const (
	shadersDir = "shaders"
	vertExt    = ".vert"
	fragExt    = ".frag"
)

type BlockBinder interface {
	BindBlocksFor(ctx context.Context, program Program) error
}

type stageFile struct {
	stage Stage
	ext   string
}

type shaderLoader struct {
	service    Service
	binder     BlockBinder
	fileLoader files.Loader
	name       string

	sources map[Stage]string
}

func NewShaderLoader(service Service, binder BlockBinder, fileLoader files.Loader, name string) loader.Job {
	l := &shaderLoader{
		service:    service,
		binder:     binder,
		fileLoader: fileLoader,
		name:       name,
		sources:    make(map[Stage]string, len(builtinStageFiles())),
	}

	return loader.NewJob(name, l.start, l.commit)
}

func (l *shaderLoader) start(ctx context.Context) error {
	for _, file := range builtinStageFiles() {
		code, err := l.fileLoader.LoadBytes(ctx, path.Join(shadersDir, l.name+file.ext))
		if err != nil {
			return fmt.Errorf("loading %s source: %w", file.ext, err)
		}

		l.sources[file.stage] = string(code)
	}

	return nil
}

func (l *shaderLoader) commit(ctx context.Context) error {
	program, err := l.buildProgram(ctx)
	if err != nil {
		return err
	}

	if err := l.binder.BindBlocksFor(ctx, program); err != nil {
		return fmt.Errorf("binding uniform blocks: %w", err)
	}

	return nil
}

func (l *shaderLoader) buildProgram(ctx context.Context) (Program, error) {
	builder := NewProgramBuilder()

	for _, file := range builtinStageFiles() {
		shaderObj, err := l.service.LoadGlslShader(ctx, l.sources[file.stage], file.stage)
		if err != nil {
			return Program{}, fmt.Errorf("compiling %s source: %w", file.ext, err)
		}

		builder.Set(shaderObj)
	}

	program, err := l.service.BuildProgram(ctx, builder, l.name)
	if err != nil {
		return Program{}, fmt.Errorf("linking program: %w", err)
	}

	return program, nil
}

func builtinStageFiles() []stageFile {
	return []stageFile{
		{VertexStage, vertExt},
		{FragmentStage, fragExt},
	}
}
