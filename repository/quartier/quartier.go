// Package quartier lit les quartiers en base.
package quartier

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const lister = `
SELECT q.id, q.slug, q.nom,
       coalesce(t.texte, fr.texte, '') AS texte,
       coalesce(t.langue, 'fr')        AS langue_texte,
       ARRAY(SELECT langue FROM quartier_traductions WHERE quartier_id = q.id AND relue ORDER BY langue)
FROM quartiers q
LEFT JOIN quartier_traductions t  ON t.quartier_id = q.id AND t.langue = $1
LEFT JOIN quartier_traductions fr ON fr.quartier_id = q.id AND fr.langue = 'fr'
WHERE q.actif
ORDER BY q.position, q.nom`

func (r *Repository) Lister(ctx context.Context, langue models.Langue) ([]models.Quartier, error) {
	lignes, err := r.db.Query(ctx, lister, string(langue))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Quartier])
}
