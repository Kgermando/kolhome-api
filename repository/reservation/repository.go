// Package reservation enregistre les réservations, les dates prises et les paiements.
package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDatesPrises     = errors.New("dates déjà prises")
	ErrReferencePrise  = errors.New("référence de paiement déjà utilisée")
	ErrPaiementEnCours = errors.New("un paiement de ce type existe déjà")
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Tx regroupe les opérations à faire ensemble ou pas du tout.
type Tx struct{ tx pgx.Tx }

func (r *Repository) Ensemble(ctx context.Context, faire func(Tx) error) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error { return faire(Tx{tx}) })
}

// traduire reconnaît les refus de la base par le nom de la contrainte.
func traduire(err error) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return err
	}
	switch pg.ConstraintName {
	case "dates_libres":
		return ErrDatesPrises
	case "paiement_reference_unique":
		return ErrReferencePrise
	case "paiement_unique_par_type":
		return ErrPaiementEnCours
	}
	return err
}

func (t Tx) evenement(ctx context.Context, reservation uuid.UUID, genre string, auteur uuid.UUID) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO reservation_evenements (reservation_id, type, auteur_id) VALUES ($1, $2, $3)`,
		reservation, genre, auteur)
	return err
}
