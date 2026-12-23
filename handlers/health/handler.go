// Package health indique si l'API et sa base répondent.
package health

import "github.com/jackc/pgx/v5/pgxpool"

type Handler struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Handler { return &Handler{db: db} }
