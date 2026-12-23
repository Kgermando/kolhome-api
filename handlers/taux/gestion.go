package taux

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) Historique(c *gin.Context) {
	liste, err := h.service.Historique(c.Request.Context())
	utils.Repondre(c, liste, err)
}

func (h *Handler) Saisir(c *gin.Context) {
	var corps struct {
		CDFParUSDE4 int64 `json:"cdfParUsdE4"`
		Confirme    bool  `json:"confirme"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.Saisir(c.Request.Context(), middleware.UtilisateurDe(c).ID, corps.CDFParUSDE4, corps.Confirme))
}

func (h *Handler) Decider(c *gin.Context) {
	var corps struct {
		Accepte bool `json:"accepte"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.Decider(c.Request.Context(), middleware.UtilisateurDe(c).ID, utils.ID(c, "id"), corps.Accepte))
}
