package photo

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/gen2brain/webp"

	"github.com/kgermando/kolhome-api/services/stockage"
)

func unie(l, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, l, h))
	for y := range h {
		for x := range l {
			img.Set(x, y, color.RGBA{201, 151, 59, 255})
		}
	}
	return img
}

func TestEnregistrerToutesLesTailles(t *testing.T) {
	dossier := t.TempDir()
	r, err := Enregistrer(context.Background(), stockage.NewDisque(dossier), unie(2000, 3000)) // photo verticale
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dossier, r.Chemin+"-partage.jpg")); err != nil {
		t.Fatal(err)
	}
	for _, l := range Largeurs {
		f, err := os.Open(filepath.Join(dossier, fmt.Sprintf("%s-%d.webp", r.Chemin, l)))
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := webp.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width != l || cfg.Height != l*3/4 {
			t.Errorf("variante %d : %dx%d, %v", l, cfg.Width, cfg.Height, err)
		}
	}
}

func TestReduireGardeLaCouleurEtNAgranditPas(t *testing.T) {
	if c := reduire(unie(1000, 750), 320).RGBAAt(100, 100); c != (color.RGBA{201, 151, 59, 255}) {
		t.Errorf("couleur altérée : %v", c)
	}
	if l := reduire(unie(200, 150), 320).Bounds().Dx(); l != 200 {
		t.Errorf("image agrandie à %d", l)
	}
}
