package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/utils"
)

const (
	CookieSession  = "kh_session"
	cleUtilisateur = "utilisateur"
)

// Jeton lit le cookie du site, ou l'en-tête Authorization des applications mobiles.
func Jeton(c *gin.Context) string {
	if jeton, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer "); ok {
		return jeton
	}
	jeton, _ := c.Cookie(CookieSession)
	return jeton
}

// Connecte refuse les requêtes sans session valide.
func Connecte(s *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := s.Reconnaitre(c.Request.Context(), Jeton(c))
		if err != nil {
			utils.ErreurInterne(c, err)
			return
		}
		if u == nil {
			utils.Erreur(c, http.StatusUnauthorized, "non_connecte", "Connectez-vous pour continuer.")
			return
		}
		c.Set(cleUtilisateur, *u)
		c.Header("Cache-Control", "private, no-store")
		c.Next()
	}
}

// UtilisateurDe ne s'utilise que derrière Connecte.
func UtilisateurDe(c *gin.Context) models.Utilisateur {
	return c.MustGet(cleUtilisateur).(models.Utilisateur)
}
