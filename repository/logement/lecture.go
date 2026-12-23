package logement

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// champs renvoie les destinations des colonnes communes, dans leur ordre.
func champs(l *models.LogementResume) []any {
	return []any{
		&l.ID, &l.Slug, &l.Type, &l.Nom, &l.LangueTexte,
		&l.Quartier.Slug, &l.Quartier.Nom, &l.Chambres, &l.Capacite, &l.PrixNuitCents,
		&l.Verifie, &l.Exemple, &l.PublieLe, &l.Complet, &l.Equipements,
	}
}

func lireResume(ligne pgx.CollectableRow) (models.LogementResume, error) {
	var (
		l      models.LogementResume
		id     *uuid.UUID
		chemin *string
		photo  = models.Media{Type: "photo"}
	)
	err := ligne.Scan(append(champs(&l), &id, &photo.Piece, &chemin, &photo.Largeur, &photo.Hauteur)...)
	if err == nil && id != nil {
		photo.ID, photo.Chemin = *id, *chemin
		l.Photo = &photo
	}
	return l, err
}
