package machine

import (
	"fmt"

	"game/graphic"
	"game/graphic/drawable"
	"game/graphic/scene"
	"game/pkg/math/shape"
)

const (
	sceneTiles  = 16
	playerScale = 0.5
)

func buildInGameScene(g *graphic.Graphic) (*scene.Scene, *scene.Sprite, error) {
	program, ok := g.Shader().Program(graphic.SpriteProgram)
	if !ok {
		return nil, nil, fmt.Errorf("%w: %s", ErrProgramNotFound, graphic.SpriteProgram)
	}

	texture, ok := g.Textures().Texture(graphic.TileTexture)
	if !ok {
		return nil, nil, fmt.Errorf("%w: %s", ErrTextureNotFound, graphic.TileTexture)
	}

	scn := scene.NewScene(drawable.DrawOpts{Program: program, Texture: texture})

	width, height := float32(texture.Width), float32(texture.Height)
	fullTexture := shape.NewRect(1, 1)

	for _, tile := range scene.NewGrid(sceneTiles, sceneTiles, width, height, fullTexture) {
		scn.Add(tile)
	}

	player := scene.NewSprite(shape.NewRect(width*playerScale, height*playerScale), fullTexture)
	scn.Add(player)

	return scn, player, nil
}
