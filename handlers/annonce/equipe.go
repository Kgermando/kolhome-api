package annonce

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) FixerCommission(c *gin.Context) {
	var corps struct {
		Bps int `json:"commissionBps"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	a, err := h.service.FixerCommission(c.Request.Context(), auteur(c), utils.ID(c, "id"), corps.Bps)
	utils.Repondre(c, a, err)
}

func (h *Handler) Verifier(c *gin.Context) {
	var corps struct {
		Verifie bool `json:"verifie"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	a, err := h.service.Verifier(c.Request.Context(), auteur(c), utils.ID(c, "id"), corps.Verifie)
	utils.Repondre(c, a, err)
}

func (h *Handler) ChangerStatut(c *gin.Context) {
	var corps struct {
		Statut   models.StatutAnnonce `json:"statut"`
		Remarque string               `json:"remarque"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	a, err := h.service.ChangerStatut(c.Request.Context(), auteur(c), utils.ID(c, "id"), corps.Statut, corps.Remarque)
	utils.Repondre(c, a, err)
}

// Traduire : PUT /logements/:id/traductions/:langue, avec { nom, description, relue }. Un nom vide retire la traduction.
func (h *Handler) Traduire(c *gin.Context) {
	var corps models.SaisieTraduction
	if !utils.LireJSON(c, &corps) {
		return
	}
	a, err := h.service.Traduire(c.Request.Context(), auteur(c), utils.ID(c, "id"), models.Langue(c.Param("langue")), corps)
	utils.Repondre(c, a, err)
}
