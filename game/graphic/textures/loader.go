package textures

import (
	"context"
	"fmt"
	"path"

	"game/core/loader"
	"game/pkg/files"
)

const (
	texturesDir = "textures"
	pngExt      = ".png"
)

type textureLoader struct {
	service    Service
	fileLoader files.Loader
	name       string

	image files.Image
}

func NewTextureLoader(service Service, fileLoader files.Loader, name string) loader.Job {
	l := &textureLoader{
		service:    service,
		fileLoader: fileLoader,
		name:       name,
	}

	return loader.NewJob(name, l.start, l.commit)
}

func (l *textureLoader) start(ctx context.Context) error {
	image, err := l.fileLoader.LoadImage(ctx, path.Join(texturesDir, l.name+pngExt))
	if err != nil {
		return fmt.Errorf("image loading: %w", err)
	}

	l.image = image

	return nil
}

func (l *textureLoader) commit(ctx context.Context) error {
	_, err := l.service.CreateTexture(ctx, l.name, l.image.Width, l.image.Height, l.image.Pixels)
	if err != nil {
		return fmt.Errorf("creating texture: %w", err)
	}

	return nil
}
