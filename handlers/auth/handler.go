// Package auth expose l'inscription, la connexion et la session.
package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/services/google"
)

type Handler struct {
	service *service.Service
	// https : cookie réservé aux connexions sécurisées, en production.
	https  bool
	google *google.Verificateur
}

func New(s *service.Service, https bool, g *google.Verificateur) *Handler {
	return &Handler{service: s, https: https, google: g}
}

const appareilMobile = "mobile"

// repondre donne le jeton dans un cookie illisible par JavaScript. Seules les applications
// mobiles le reçoivent dans la réponse.
func (h *Handler) repondre(c *gin.Context, statut int, s service.Session, appareil string) {
	middleware.DefinirUtilisateur(c, s.Utilisateur)
	c.Header("Cache-Control", "no-store")
	if appareil == appareilMobile {
		c.JSON(statut, gin.H{"utilisateur": s.Utilisateur, "jeton": s.Jeton})
		return
	}
	h.poserCookie(c, s.Jeton, int(service.DureeSession.Seconds()))
	c.JSON(statut, gin.H{"utilisateur": s.Utilisateur})
}

func (h *Handler) poserCookie(c *gin.Context, valeur string, duree int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: middleware.CookieSession, Value: valeur, Path: "/api", MaxAge: duree,
		HttpOnly: true, Secure: h.https, SameSite: http.SameSiteLaxMode,
	})
}
