package middleware

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Role s'utilise derrière Connecte et refuse les autres comptes.
func Role(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, UtilisateurDe(c).Role) {
			utils.Erreur(c, http.StatusForbidden, "acces_refuse", "Votre compte n'a pas accès à cette page.")
			return
		}
		c.Next()
	}
}
