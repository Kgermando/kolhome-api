package logement

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// PageSitemap est une page publique à annoncer aux moteurs de recherche.
type PageSitemap struct {
	Slug       string
	ModifieeLe time.Time
	Langues    []models.Langue
}

// Pour les deux requêtes : seulement des logements publiés, vérifiés, jamais des exemples.
const fichesSitemap = `
SELECT l.slug, greatest(l.modifie_le, max(t.modifie_le)),
       array_agg(t.langue ORDER BY t.langue) FILTER (WHERE t.relue)
FROM logements l JOIN logement_traductions t ON t.logement_id = l.id
WHERE l.statut = 'publie' AND l.verifie_le IS NOT NULL AND NOT l.exemple
GROUP BY l.id HAVING bool_or(t.relue) ORDER BY l.slug`

const quartiersSitemap = `
SELECT q.slug,
       greatest(max(q.modifie_le), (SELECT max(modifie_le) FROM quartier_traductions WHERE quartier_id = q.id), max(l.modifie_le)),
       ARRAY(SELECT langue FROM quartier_traductions WHERE quartier_id = q.id AND relue ORDER BY langue)
FROM quartiers q JOIN logements l ON l.quartier_id = q.id
WHERE q.actif AND l.statut = 'publie' AND l.verifie_le IS NOT NULL AND NOT l.exemple
GROUP BY q.id ORDER BY q.position`

func (r *Repository) FichesSitemap(ctx context.Context) ([]PageSitemap, error) {
	return r.pages(ctx, fichesSitemap)
}

func (r *Repository) QuartiersSitemap(ctx context.Context) ([]PageSitemap, error) {
	return r.pages(ctx, quartiersSitemap)
}

func (r *Repository) pages(ctx context.Context, sql string) ([]PageSitemap, error) {
	lignes, err := r.db.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[PageSitemap])
}
