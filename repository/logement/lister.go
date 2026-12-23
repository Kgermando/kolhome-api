package logement

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

type Filtre struct {
	Quartier string
	Prix     models.TranchePrix
	Limite   int
	Decalage int
}

const condition = `
WHERE l.statut = 'publie' AND (NOT l.exemple OR $2)
  AND ($3 = '' OR q.slug = $3)
  AND l.prix_nuit_cents > $4
  AND ($5 = 0 OR l.prix_nuit_cents <= $5)`

const lister = `SELECT ` + colonnes + `, p.id, p.piece, p.chemin, p.largeur, p.hauteur` + jointures + `
LEFT JOIN LATERAL (
    SELECT id, piece, chemin, largeur, hauteur FROM medias
    WHERE logement_id = l.id AND type = 'photo' ORDER BY position LIMIT 1
) p ON true` + condition + `
ORDER BY l.publie_le DESC, l.id DESC
LIMIT $6 OFFSET $7`

const compter = `
SELECT count(*) FROM logements l JOIN quartiers q ON q.id = l.quartier_id
WHERE l.statut = 'publie' AND (NOT l.exemple OR $1)
  AND ($2 = '' OR q.slug = $2)
  AND l.prix_nuit_cents > $3
  AND ($4 = 0 OR l.prix_nuit_cents <= $4)`

func (r *Repository) Lister(ctx context.Context, langue models.Langue, f Filtre) ([]models.LogementResume, error) {
	lignes, err := r.db.Query(ctx, lister, string(langue), r.avecExemples,
		f.Quartier, f.Prix.MinCents, f.Prix.MaxCents, f.Limite, f.Decalage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, lireResume)
}

func (r *Repository) Compter(ctx context.Context, f Filtre) (int, error) {
	var total int
	err := r.db.QueryRow(ctx, compter, r.avecExemples, f.Quartier, f.Prix.MinCents, f.Prix.MaxCents).Scan(&total)
	return total, err
}
