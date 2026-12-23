// Package demo crée des annonces d'exemple pour essayer le site en local.
package demo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	depot "github.com/kgermando/kolhome-api/repository/demo"
	"github.com/kgermando/kolhome-api/services/photo"
	"github.com/kgermando/kolhome-api/services/stockage"
)

// Preparer crée les annonces d'exemple si elles n'existent pas encore.
func Preparer(ctx context.Context, db *pgxpool.Pool, st stockage.Stockage) error {
	r := depot.New(db)
	presente, err := r.DejaPresente(ctx)
	if err != nil {
		return err
	}
	if !presente {
		if err := creer(ctx, r, st); err != nil {
			return err
		}
	}
	return r.RendreReservable(ctx)
}

func creer(ctx context.Context, r *depot.Repository, st stockage.Stockage) error {
	annonces := exemples()
	for i := range annonces {
		// Une annonce sur quatre reste sans photo, pour voir la vignette d'attente.
		if i%4 == 3 {
			continue
		}
		for j, piece := range []string{"salon", "chambre", "cuisine"} {
			p, err := photo.Enregistrer(ctx, st, illustration(i, j))
			if err != nil {
				return err
			}
			annonces[i].Photos = append(annonces[i].Photos,
				depot.Photo{Piece: piece, Chemin: p.Chemin, Largeur: p.Largeur, Hauteur: p.Hauteur})
		}
	}
	return r.Creer(ctx, annonces)
}
