package reservation

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) DuProprietaire(c *gin.Context) {
	liste, err := h.service.DuProprietaire(c.Request.Context(), middleware.UtilisateurDe(c).ID)
	utils.Repondre(c, liste, err)
}

func (h *Handler) Dates(c *gin.Context) {
	dates, err := h.service.Dates(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c))
	utils.Repondre(c, dates, err)
}

func (h *Handler) Bloquer(c *gin.Context) {
	var p models.Periode
	if !utils.LireJSON(c, &p) {
		return
	}
	dates, err := h.service.Bloquer(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c), p)
	utils.Repondre(c, dates, err)
}

func (h *Handler) Debloquer(c *gin.Context) {
	dates, err := h.service.Debloquer(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c), utils.ID(c, "date"))
	utils.Repondre(c, dates, err)
}
