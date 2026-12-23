package reservation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) PourEquipe(c *gin.Context) {
	page, ok := utils.Page(c)
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "page_invalide", "Cette page n'existe pas.")
		return
	}
	liste, err := h.service.PourEquipe(c.Request.Context(), c.Query("statut"), c.Query("recherche"), page)
	utils.Repondre(c, liste, err)
}

func (h *Handler) UnePourEquipe(c *gin.Context) {
	r, err := h.service.UnePourEquipe(c.Request.Context(), idDe(c))
	utils.Repondre(c, r, err)
}

func (h *Handler) AnnulerPourLeClient(c *gin.Context) {
	utils.Terminer(c, h.service.AnnulerPourLeClient(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c)))
}

func (h *Handler) PaiementsAVerifier(c *gin.Context) {
	liste, err := h.service.PaiementsAVerifier(c.Request.Context())
	utils.Repondre(c, liste, err)
}

func (h *Handler) ConfirmerPaiement(c *gin.Context) {
	utils.Terminer(c, h.service.ConfirmerPaiement(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c)))
}

func (h *Handler) RejeterPaiement(c *gin.Context) {
	var corps struct {
		Motif string `json:"motif"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.RejeterPaiement(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c), corps.Motif))
}

func (h *Handler) RemboursementsAFaire(c *gin.Context) {
	liste, err := h.service.RemboursementsAFaire(c.Request.Context())
	utils.Repondre(c, liste, err)
}

func (h *Handler) MarquerRembourse(c *gin.Context) {
	utils.Terminer(c, h.service.MarquerRembourse(c.Request.Context(), middleware.UtilisateurDe(c).ID, idDe(c)))
}
