package logement

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Lister répond à GET /api/v1/logements?quartier=&prix=&page=&langue=.
func (h *Handler) Lister(c *gin.Context) {
	prix, ok := models.TrouverTranche(c.Query("prix"))
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "prix_inconnu", "Cette tranche de prix n'existe pas.")
		return
	}
	page, ok := utils.Page(c)
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "page_invalide", "Le numéro de page est incorrect.")
		return
	}
	liste, err := h.service.Lister(c.Request.Context(), middleware.LangueDe(c), c.Query("quartier"), prix, page)
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, liste)
}
