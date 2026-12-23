// Package logement expose le catalogue public en HTTP.
package logement

import (
	"github.com/jackc/pgx/v5/pgxpool"

	depot "github.com/kgermando/kolhome-api/repository/logement"
	service "github.com/kgermando/kolhome-api/services/logement"
)

type Handler struct{ service *service.Service }

func New(db *pgxpool.Pool, demo bool) *Handler {
	return &Handler{service: service.New(depot.New(db, demo))}
}
