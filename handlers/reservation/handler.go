// Package reservation expose les disponibilités, les devis et les réservations du client.
package reservation

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	service "github.com/kgermando/kolhome-api/services/reservation"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

// idDe renvoie un UUID nul, donc introuvable, si l'adresse est incorrecte.
func idDe(c *gin.Context) uuid.UUID {
	id, _ := uuid.Parse(c.Param("id"))
	return id
}
