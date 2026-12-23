package quartier

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/utils"
)

// Lister répond à GET /api/v1/quartiers?langue=fr|en|sw.
func (h *Handler) Lister(c *gin.Context) {
	quartiers, err := h.service.Lister(c.Request.Context(), middleware.LangueDe(c))
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.JSON(http.StatusOK, quartiers)
}
