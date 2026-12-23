package logement

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

const trouver = `SELECT ` + colonnes + `, coalesce(nullif(t.description, ''), fr.description),
    ARRAY(SELECT langue FROM logement_traductions WHERE logement_id = l.id AND relue ORDER BY langue)` + jointures + `
WHERE l.slug = $3 AND l.statut = 'publie' AND (NOT l.exemple OR $2)`

const medias = `
SELECT id, type, piece, chemin, largeur, hauteur FROM medias
WHERE logement_id = $1 ORDER BY position, id`

// Trouver renvoie nil si aucun logement publié ne porte ce slug.
func (r *Repository) Trouver(ctx context.Context, langue models.Langue, slug string) (*models.LogementDetail, error) {
	var l models.LogementDetail
	err := r.db.QueryRow(ctx, trouver, string(langue), r.avecExemples, slug).
		Scan(append(champs(&l.LogementResume), &l.Description, &l.Langues)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, r.chargerMedias(ctx, &l)
}

func (r *Repository) chargerMedias(ctx context.Context, l *models.LogementDetail) error {
	lignes, err := r.db.Query(ctx, medias, l.ID)
	if err != nil {
		return err
	}
	tous, err := pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Media])
	if err != nil {
		return err
	}
	l.Photos = []models.Media{}
	for _, m := range tous {
		switch {
		case m.Type == "photo":
			l.Photos = append(l.Photos, m)
		case l.Video == nil:
			l.Video = &m
		}
	}
	if len(l.Photos) > 0 {
		l.Photo = &l.Photos[0]
	}
	return nil
}

// SlugActuel suit une ancienne adresse. Vide si elle est inconnue.
func (r *Repository) SlugActuel(ctx context.Context, ancien string) (string, error) {
	return r.texte(ctx, `
SELECT l.slug FROM logement_anciens_slugs a JOIN logements l ON l.id = a.logement_id
WHERE a.slug = $1 AND l.statut = 'publie' AND (NOT l.exemple OR $2)`, ancien, r.avecExemples)
}

// Retire indique si ce slug est celui d'un logement archivé.
func (r *Repository) Retire(ctx context.Context, slug string) (bool, error) {
	statut, err := r.texte(ctx, `
SELECT statut FROM logements WHERE statut = 'archive' AND (slug = $1
    OR id = (SELECT logement_id FROM logement_anciens_slugs WHERE slug = $1))`, slug)
	return statut != "", err
}

func (r *Repository) texte(ctx context.Context, sql string, args ...any) (string, error) {
	var valeur string
	err := r.db.QueryRow(ctx, sql, args...).Scan(&valeur)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return valeur, err
}
