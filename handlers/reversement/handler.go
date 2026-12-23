// Package reversement expose les versements aux propriétaires.
package reversement

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/reversement"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

func (h *Handler) AFaire(c *gin.Context) {
	liste, err := h.service.AFaire(c.Request.Context())
	utils.Repondre(c, liste, err)
}

func (h *Handler) Tous(c *gin.Context) {
	liste, err := h.service.Lister(c.Request.Context(), nil)
	utils.Repondre(c, liste, err)
}

func (h *Handler) DuProprietaire(c *gin.Context) {
	id := middleware.UtilisateurDe(c).ID
	liste, err := h.service.Lister(c.Request.Context(), &id)
	utils.Repondre(c, liste, err)
}

func (h *Handler) Enregistrer(c *gin.Context) {
	var v service.Versement
	if !utils.LireJSON(c, &v) {
		return
	}
	utils.Terminer(c, h.service.Enregistrer(c.Request.Context(), middleware.UtilisateurDe(c).ID, v))
}

// Releve : GET /admin/reversements/:id/releve.pdf ou /proprietaire/reversements/:id/releve.pdf.
func (h *Handler) Releve(c *gin.Context) {
	var proprietaire *uuid.UUID
	if u := middleware.UtilisateurDe(c); !u.Role.KolHome() {
		proprietaire = &u.ID
	}
	pdf, err := h.service.Releve(c.Request.Context(), utils.ID(c, "id"), proprietaire)
	utils.PDF(c, "releve-kolhome.pdf", pdf, err)
}
