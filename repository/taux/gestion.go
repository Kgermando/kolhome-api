package taux

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (r *Repository) Historique(ctx context.Context) ([]models.TauxHistorique, error) {
	lignes, err := r.db.Query(ctx, `SELECT t.id, t.jour::text, t.vendeur_e4, t.source, t.statut, u.nom_complet, t.cree_le
FROM taux_change t LEFT JOIN utilisateurs u ON u.id = t.auteur_id ORDER BY t.jour DESC, t.cree_le DESC LIMIT 30`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.TauxHistorique])
}

func (r *Repository) AjouterManuel(ctx context.Context, jour string, vendeurE4 int64, auteur uuid.UUID) error {
	_, err := r.db.Exec(ctx, `INSERT INTO taux_change (jour, moyen_e4, vendeur_e4, source, statut, auteur_id)
VALUES ($1::date, $2, $2, 'manuelle', 'valide', $3)`, jour, vendeurE4, auteur)
	return err
}

// Decider accepte ou refuse un taux suspect. Renvoie faux s'il ne l'est plus.
func (r *Repository) Decider(ctx context.Context, id, auteur uuid.UUID, accepte bool) (bool, error) {
	statut := "refuse"
	if accepte {
		statut = "valide"
	}
	res, err := r.db.Exec(ctx, `UPDATE taux_change SET statut = $2, auteur_id = $3 WHERE id = $1 AND statut = 'suspect'`, id, statut, auteur)
	return res.RowsAffected() == 1, err
}
