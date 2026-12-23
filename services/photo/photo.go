// Package photo prépare les photos : cadrage 4:3 et variantes WebP de plusieurs tailles.
package photo

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"

	"github.com/gen2brain/webp"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/services/stockage"
)

// Largeurs des variantes. Le site utilise les mêmes dans srcset (core/api/photos.ts).
var Largeurs = []int{320, 640, 960, 1280}

const (
	qualite = 72
	// Aperçu WhatsApp et réseaux sociaux : en JPEG, lu partout.
	largeurPartage = 1200
	qualitePartage = 80
)

// Resultat décrit la plus grande variante, à enregistrer dans la table medias.
type Resultat struct {
	Chemin           string
	Largeur, Hauteur int
}

// Cles : tous les fichiers d'une photo, la variante de partage en dernier.
func Cles(chemin string) []string {
	cles := make([]string, 0, len(Largeurs)+1)
	for _, largeur := range Largeurs {
		cles = append(cles, fmt.Sprintf("%s-%d.webp", chemin, largeur))
	}
	return append(cles, chemin+"-partage.jpg")
}

// Enregistrer prépare et range toutes les variantes. En cas d'échec, rien ne reste dans le stockage.
func Enregistrer(ctx context.Context, st stockage.Stockage, source image.Image) (Resultat, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Resultat{}, err
	}
	nom := id.String()
	chemin := nom[len(nom)-2:] + "/" + nom
	cadree := cadrer(source)
	cles := Cles(chemin)
	for i, largeur := range Largeurs {
		var b bytes.Buffer
		if err := webp.Encode(&b, reduire(cadree, largeur), webp.Options{Quality: qualite, Method: webp.DefaultMethod}); err != nil {
			return Resultat{}, err
		}
		if err := st.Ecrire(ctx, cles[i], b.Bytes(), "image/webp"); err != nil {
			Supprimer(ctx, st, chemin)
			return Resultat{}, err
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, reduire(cadree, largeurPartage), &jpeg.Options{Quality: qualitePartage}); err != nil {
		return Resultat{}, err
	}
	if err := st.Ecrire(ctx, cles[len(cles)-1], b.Bytes(), "image/jpeg"); err != nil {
		Supprimer(ctx, st, chemin)
		return Resultat{}, err
	}
	largeur := Largeurs[len(Largeurs)-1]
	return Resultat{Chemin: chemin, Largeur: largeur, Hauteur: largeur * 3 / 4}, nil
}
