// Package quartier expose les quartiers en HTTP.
package quartier

import (
	"github.com/jackc/pgx/v5/pgxpool"

	depot "github.com/kgermando/kolhome-api/repository/quartier"
	service "github.com/kgermando/kolhome-api/services/quartier"
)

type Handler struct{ service *service.Service }

func New(db *pgxpool.Pool) *Handler {
	return &Handler{service: service.New(depot.New(db))}
}
