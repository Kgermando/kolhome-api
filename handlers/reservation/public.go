package reservation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// DatesPrises répond à GET /api/v1/logements/:slug/dates-prises.
func (h *Handler) DatesPrises(c *gin.Context) {
	periodes, err := h.service.DatesPrises(c.Request.Context(), c.Param("slug"))
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, periodes)
}

// Devis répond à GET /api/v1/logements/:slug/devis?arrivee=&depart=.
func (h *Handler) Devis(c *gin.Context) {
	devis, err := h.service.Devis(c.Request.Context(), c.Param("slug"), models.Periode{Debut: c.Query("arrivee"), Fin: c.Query("depart")})
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, devis)
}
