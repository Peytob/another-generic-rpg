package scene

import "game/pkg/math/shape"

func NewGrid(cols, rows int, width, height float32, textureRect shape.Rect) []*Sprite {
	sprites := make([]*Sprite, 0, cols*rows)
	rect := shape.NewRect(width, height)

	for row := range rows {
		for col := range cols {
			sprite := NewSprite(rect, textureRect)
			sprite.Transformation().SetPosition(float32(col)*width, float32(row)*height)

			sprites = append(sprites, sprite)
		}
	}

	return sprites
}
