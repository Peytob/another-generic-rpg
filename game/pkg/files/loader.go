package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type Loader interface {
	LoadBytes(ctx context.Context, name string) ([]byte, error)
	LoadImage(ctx context.Context, name string) (Image, error)
}

type loader struct {
	root string
}

func NewLoader(root string) Loader {
	return &loader{
		root: root,
	}
}

func (l *loader) LoadBytes(ctx context.Context, name string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("loading %s: %w", name, err)
	}

	data, err := os.ReadFile(l.resolve(name))
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", name, err)
	}

	return data, nil
}

func (l *loader) LoadImage(ctx context.Context, name string) (Image, error) {
	data, err := l.LoadBytes(ctx, name)
	if err != nil {
		return Image{}, fmt.Errorf("image loading: %w", err)
	}

	img, err := decodePNG(data)
	if err != nil {
		return Image{}, fmt.Errorf("decoding %s: %w", name, err)
	}

	return img, nil
}

func (l *loader) resolve(name string) string {
	return filepath.Join(l.root, filepath.FromSlash(name))
}
