package logement

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/logement"
	"github.com/kgermando/kolhome-api/utils"
)

// Montrer répond à GET /api/v1/logements/:slug.
//
// Ancienne adresse : 404 avec le code « deplace » et le nouveau slug, plutôt qu'une
// redirection HTTP que les clients suivraient sans pouvoir corriger leur propre adresse.
func (h *Handler) Montrer(c *gin.Context) {
	l, err := h.service.Trouver(c.Request.Context(), middleware.LangueDe(c), c.Param("slug"))
	var deplace service.ErrDeplace
	switch {
	case err == nil:
		c.Header("Cache-Control", "public, max-age=60")
		c.JSON(http.StatusOK, l)
	case errors.As(err, &deplace):
		c.JSON(http.StatusNotFound, gin.H{"erreur": gin.H{
			"code": "deplace", "message": "Ce logement a changé d'adresse.", "slug": deplace.Slug,
		}})
	case errors.Is(err, service.ErrRetire):
		utils.Erreur(c, http.StatusGone, "retire", "Ce logement n'est plus proposé.")
	case errors.Is(err, service.ErrIntrouvable):
		utils.Erreur(c, http.StatusNotFound, "introuvable", "Ce logement n'existe pas.")
	default:
		utils.ErreurInterne(c, err)
	}
}
