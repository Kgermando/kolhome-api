package demo

import (
	"image"
	"image/color"
	"image/draw"
)

var (
	murs    = []color.RGBA{{0xf4, 0xef, 0xe7, 255}, {0xe3, 0xef, 0xe0, 255}, {0xf3, 0xe6, 0xc8, 255}}
	nuit    = color.RGBA{0x14, 0x20, 0x2c, 255}
	bois    = color.RGBA{0x9c, 0x6f, 0x22, 255}
	or      = color.RGBA{0xc9, 0x97, 0x3b, 255}
	lumiere = color.RGBA{0xe9, 0xc7, 0x7a, 255}
)

// illustration dessine une pièce très simple : un décor, pas une fausse photo.
func illustration(annonce, piece int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 960))
	bloc := func(x, y, l, h int, c color.RGBA) {
		draw.Draw(img, image.Rect(x, y, x+l, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	bloc(0, 0, 1280, 960, murs[annonce%len(murs)])
	bloc(0, 720, 1280, 240, bois)
	bloc(120, 140, 300, 340, lumiere)
	bloc(262, 140, 16, 340, nuit)
	switch piece {
	case 0: // canapé
		bloc(540, 480, 600, 160, nuit)
		bloc(500, 580, 680, 180, nuit)
		bloc(580, 520, 140, 120, or)
	case 1: // lit
		bloc(560, 400, 60, 380, nuit)
		bloc(620, 600, 560, 160, or)
		bloc(640, 540, 160, 70, color.RGBA{255, 255, 255, 255})
	default: // plan de travail
		bloc(520, 520, 660, 240, nuit)
		bloc(520, 500, 660, 28, or)
		bloc(520, 180, 660, 160, nuit)
	}
	return img
}
