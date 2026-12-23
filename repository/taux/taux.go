// Package taux garde l'historique des taux de la Banque Centrale du Congo.
package taux

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Actuel renvoie le dernier taux valide, ou nil s'il n'y en a aucun.
func (r *Repository) Actuel(ctx context.Context) (*models.Taux, error) {
	var t models.Taux
	err := r.db.QueryRow(ctx, `SELECT id, jour::text, moyen_e4, vendeur_e4 FROM taux_change
WHERE statut = 'valide' ORDER BY jour DESC, cree_le DESC LIMIT 1`).Scan(&t.ID, &t.Jour, &t.MoyenE4, &t.VendeurE4)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &t, err
}

func (r *Repository) DejaRecupere(ctx context.Context, jour string) (bool, error) {
	var fait bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM taux_change WHERE source = 'automatique' AND jour = $1::date)`, jour).Scan(&fait)
	return fait, err
}

// Ajouter ne remplace jamais le taux automatique déjà enregistré pour ce jour. Renvoie faux dans ce cas.
func (r *Repository) Ajouter(ctx context.Context, t models.Taux, suspect bool) (bool, error) {
	statut := "valide"
	if suspect {
		statut = "suspect"
	}
	res, err := r.db.Exec(ctx, `INSERT INTO taux_change (jour, moyen_e4, vendeur_e4, source, statut)
VALUES ($1::date, $2, $3, 'automatique', $4) ON CONFLICT (jour) WHERE source = 'automatique' DO NOTHING`,
		t.Jour, t.MoyenE4, t.VendeurE4, statut)
	return res.RowsAffected() == 1, err
}
