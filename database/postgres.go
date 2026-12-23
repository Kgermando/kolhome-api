// Package database gère la connexion à PostgreSQL et les migrations.
package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	essaisMax    = 10
	pauseEssai   = 2 * time.Second
	delaiParPing = 5 * time.Second
)

// Connecter ouvre le pool et réessaie tant que PostgreSQL n'est pas prêt.
func Connecter(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("configuration du pool : %w", err)
	}
	for essai := 1; ; essai++ {
		if err = ping(ctx, pool); err == nil {
			return pool, nil
		}
		if essai == essaisMax {
			break
		}
		slog.Warn("PostgreSQL indisponible, nouvel essai", "essai", essai, "erreur", err)
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(pauseEssai):
		}
	}
	pool.Close()
	return nil, fmt.Errorf("connexion à PostgreSQL après %d essais : %w", essaisMax, err)
}

func ping(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, annuler := context.WithTimeout(ctx, delaiParPing)
	defer annuler()
	return pool.Ping(ctx)
}
