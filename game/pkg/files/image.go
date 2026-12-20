package files

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

func decodePNG(data []byte) (Image, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return Image{}, fmt.Errorf("png decode: %w", err)
	}

	img := image.NewNRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)

	return Image{
		Width:  int32(img.Rect.Dx()),
		Height: int32(img.Rect.Dy()),
		Pixels: img.Pix,
	}, nil
}
