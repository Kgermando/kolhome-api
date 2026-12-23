package photo

import (
	"image"
	"image/draw"
)

// cadrer garde le plus grand rectangle 4:3 au centre de l'image.
func cadrer(src image.Image) *image.RGBA {
	b := src.Bounds()
	l, h := b.Dx(), b.Dy()
	if l*3 > h*4 {
		l = h * 4 / 3
	} else {
		h = l * 3 / 4
	}
	origine := image.Pt(b.Min.X+(b.Dx()-l)/2, b.Min.Y+(b.Dy()-h)/2)
	dst := image.NewRGBA(image.Rect(0, 0, l, h))
	draw.Draw(dst, dst.Bounds(), src, origine, draw.Src)
	return dst
}

// reduire ramène l'image à la largeur voulue en moyennant les pixels couverts.
// Une image plus petite n'est jamais agrandie.
func reduire(src *image.RGBA, largeur int) *image.RGBA {
	l, h := src.Bounds().Dx(), src.Bounds().Dy()
	if l <= largeur {
		return src
	}
	hauteur := max(1, h*largeur/l)
	dst := image.NewRGBA(image.Rect(0, 0, largeur, hauteur))
	for y := range hauteur {
		y0, y1 := y*h/hauteur, max(y*h/hauteur+1, (y+1)*h/hauteur)
		for x := range largeur {
			x0, x1 := x*l/largeur, max(x*l/largeur+1, (x+1)*l/largeur)
			moyenne(src, dst.Pix[dst.PixOffset(x, y):], x0, y0, x1, y1)
		}
	}
	return dst
}

func moyenne(src *image.RGBA, pixel []uint8, x0, y0, x1, y1 int) {
	var somme [4]int
	for y := y0; y < y1; y++ {
		ligne := src.Pix[src.PixOffset(x0, y):src.PixOffset(x1, y)]
		for i := 0; i < len(ligne); i += 4 {
			for c := range 4 {
				somme[c] += int(ligne[i+c])
			}
		}
	}
	n := (x1 - x0) * (y1 - y0)
	for c := range 4 {
		pixel[c] = uint8((somme[c] + n/2) / n)
	}
}
