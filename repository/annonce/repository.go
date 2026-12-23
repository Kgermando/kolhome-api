// Package annonce enregistre les logements, du brouillon à la publication.
package annonce

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Tx regroupe les opérations à faire ensemble ou pas du tout.
type Tx struct{ tx pgx.Tx }

func (r *Repository) Ensemble(ctx context.Context, faire func(Tx) error) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error { return faire(Tx{tx}) })
}
