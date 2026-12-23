package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) Verifier(c *gin.Context) {
	ctx, annuler := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer annuler()
	if err := h.db.Ping(ctx); err != nil {
		utils.Erreur(c, http.StatusServiceUnavailable, "base_indisponible", "La base de données ne répond pas.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"statut": "ok"})
}
