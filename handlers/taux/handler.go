// Package taux expose le taux de change du jour.
package taux

import (
	"net/http"

	"github.com/gin-gonic/gin"

	service "github.com/kgermando/kolhome-api/services/taux"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

// Montrer renvoie null si aucun taux n'est connu.
func (h *Handler) Montrer(c *gin.Context) {
	t, err := h.service.Actuel(c.Request.Context())
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=600")
	c.JSON(http.StatusOK, gin.H{"taux": t})
}
