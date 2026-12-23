package annonce

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Lister répond à GET …/logements?statut=&page=.
func (h *Handler) Lister(c *gin.Context) {
	page, ok := utils.Page(c)
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "page_invalide", "Le numéro de page est incorrect.")
		return
	}
	liste, err := h.service.Lister(c.Request.Context(), auteur(c), c.Query("statut"), page)
	utils.Repondre(c, liste, err)
}

func (h *Handler) Montrer(c *gin.Context) {
	a, err := h.service.Trouver(c.Request.Context(), auteur(c), utils.ID(c, "id"))
	utils.Repondre(c, a, err)
}

// Creer : l'équipe choisit le propriétaire ; un propriétaire crée toujours pour lui-même.
func (h *Handler) Creer(c *gin.Context) {
	var corps struct {
		models.SaisieAnnonce
		Proprietaire uuid.UUID `json:"proprietaire"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	a := auteur(c)
	proprietaire := a.ID
	if a.Admin {
		proprietaire = corps.Proprietaire
	}
	annonce, err := h.service.Creer(c.Request.Context(), a, proprietaire, corps.SaisieAnnonce)
	utils.Repondre(c, annonce, err)
}

func (h *Handler) Modifier(c *gin.Context) {
	var saisie models.SaisieAnnonce
	if !utils.LireJSON(c, &saisie) {
		return
	}
	a, err := h.service.Modifier(c.Request.Context(), auteur(c), utils.ID(c, "id"), saisie)
	utils.Repondre(c, a, err)
}

func (h *Handler) ChangerPrix(c *gin.Context) {
	var corps struct {
		PrixNuitCents int64 `json:"prixNuitCents"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	a, err := h.service.ChangerPrix(c.Request.Context(), auteur(c), utils.ID(c, "id"), corps.PrixNuitCents)
	utils.Repondre(c, a, err)
}

func (h *Handler) Soumettre(c *gin.Context) {
	a, err := h.service.Soumettre(c.Request.Context(), auteur(c), utils.ID(c, "id"))
	utils.Repondre(c, a, err)
}
