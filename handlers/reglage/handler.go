// Package reglage expose les réglages modifiables par l'équipe.
package reglage

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/reglage"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

func (h *Handler) Montrer(c *gin.Context) {
	reglages, err := h.service.Lire(c.Request.Context())
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	operateurs, err := h.service.Operateurs(c.Request.Context())
	utils.Repondre(c, gin.H{"reglages": reglages, "operateurs": operateurs}, err)
}

func (h *Handler) ChangerWhatsApp(c *gin.Context) {
	var corps struct {
		Numero string `json:"numero"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.ChangerWhatsApp(c.Request.Context(), middleware.UtilisateurDe(c).ID, corps.Numero))
}

func (h *Handler) ChangerOperateur(c *gin.Context) {
	var corps struct {
		Numero      string `json:"numero"`
		NomMarchand string `json:"nomMarchand"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.ChangerOperateur(c.Request.Context(), c.Param("code"), corps.Numero, corps.NomMarchand))
}
