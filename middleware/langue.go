// Package middleware regroupe les traitements communs aux routes.
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

const cleLangue = "langue"

// Langue lit le paramètre ?langue= (français par défaut).
func Langue(c *gin.Context) {
	langue := models.Langue(c.DefaultQuery("langue", string(models.Francais)))
	if !langue.Valide() {
		utils.Erreur(c, http.StatusBadRequest, "langue_inconnue", "Langues acceptées : fr, en, sw.")
		return
	}
	c.Set(cleLangue, langue)
	c.Next()
}

func LangueDe(c *gin.Context) models.Langue {
	if langue, ok := c.Value(cleLangue).(models.Langue); ok {
		return langue
	}
	return models.Francais
}
