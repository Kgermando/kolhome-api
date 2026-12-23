// Package annonce expose la gestion des logements, pour l'équipe et pour les propriétaires.
package annonce

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/annonce"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

func auteur(c *gin.Context) service.Auteur {
	u := middleware.UtilisateurDe(c)
	return service.Auteur{ID: u.ID, Admin: u.Role.KolHome()}
}
