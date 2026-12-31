package graphic

import (
	"game/core/loader"
	"game/graphic/shader"
	"game/graphic/textures"
	"game/graphic/uniform"
	"game/pkg/files"
)

const (
	assetsDir = "assets"
)

const (
	SpriteProgram = "sprite"
)

const (
	TileTexture = "tile"
)

type Loader struct {
	shaders  shader.Service
	uniforms uniform.Service
	textures textures.Service
	files    files.Loader
}

func newLoader(
	shaderService shader.Service,
	uniformService uniform.Service,
	textureService textures.Service,
	fileLoader files.Loader,
) *Loader {
	return &Loader{
		shaders:  shaderService,
		uniforms: uniformService,
		textures: textureService,
		files:    fileLoader,
	}
}

func (l *Loader) LoadShader(name string) loader.Job {
	return shader.NewShaderLoader(l.shaders, l.uniforms, l.files, name)
}

func (l *Loader) LoadTexture(name string) loader.Job {
	return textures.NewTextureLoader(l.textures, l.files, name)
}

func (l *Loader) Jobs() []loader.Job {
	return []loader.Job{
		l.LoadShader(SpriteProgram),
		l.LoadTexture(TileTexture),
	}
}
