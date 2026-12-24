// Package journal montre le journal des actions à l'admin.
package journal

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	service "github.com/kgermando/kolhome-api/services/journal"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

// Lister : ?compte=<id> (auteur ou cible), ?type=connexions|actions, ?page=.
func (h *Handler) Lister(c *gin.Context) {
	page, ok := utils.Page(c)
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "page_invalide", "Ce numéro de page est incorrect.")
		return
	}
	var compte *uuid.UUID
	if brut := c.Query("compte"); brut != "" {
		id, err := uuid.Parse(brut)
		if err != nil {
			utils.Erreur(c, http.StatusBadRequest, "compte_invalide", "Ce compte est incorrect.")
			return
		}
		compte = &id
	}
	liste, err := h.service.Lister(c.Request.Context(), compte, c.Query("type"), page)
	utils.Repondre(c, liste, err)
}
