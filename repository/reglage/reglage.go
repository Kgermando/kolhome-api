// Package reglage lit les réglages de l'équipe et les comptes marchands.
package reglage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Lire(ctx context.Context) (models.Reglages, error) {
	lignes, err := r.db.Query(ctx, `SELECT blocage_minutes, acompte_pct, remboursement_total_heures,
    remboursement_partiel_heures, remboursement_partiel_pct, heure_arrivee, whatsapp FROM reglages`)
	if err != nil {
		return models.Reglages{}, err
	}
	return pgx.CollectExactlyOneRow(lignes, pgx.RowToStructByPos[models.Reglages])
}

// Operateurs ne renvoie que ceux dont le numéro marchand est connu.
func (r *Repository) Operateurs(ctx context.Context) ([]models.Operateur, error) {
	lignes, err := r.db.Query(ctx, `SELECT code, nom, numero, nom_marchand FROM operateurs_paiement
WHERE numero IS NOT NULL ORDER BY position`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Operateur])
}
