package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var fichiers embed.FS

// Migrer applique les migrations en attente. Un verrou PostgreSQL évite que
// deux instances de l'API ne migrent en même temps.
func Migrer(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := fs.Sub(fichiers, "migrations")
	if err != nil {
		return err
	}
	verrou, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	migrateur, err := goose.NewProvider(goose.DialectPostgres, db, migrations, goose.WithSessionLocker(verrou))
	if err != nil {
		return fmt.Errorf("préparation des migrations : %w", err)
	}
	resultats, err := migrateur.Up(ctx)
	if err != nil {
		return fmt.Errorf("application des migrations : %w", err)
	}
	for _, r := range resultats {
		slog.Info("migration appliquée", "fichier", r.Source.Path, "duree", r.Duration)
	}
	return nil
}
