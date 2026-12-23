package reservation

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
	service "github.com/kgermando/kolhome-api/services/reservation"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) Lister(c *gin.Context) {
	reservations, err := h.service.Lister(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c).ID)
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	c.JSON(http.StatusOK, reservations)
}

func (h *Handler) Montrer(c *gin.Context) {
	r, err := h.service.Trouver(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c).ID, idDe(c))
	repondre(c, http.StatusOK, r, err)
}

func (h *Handler) Creer(c *gin.Context) {
	var d service.Demande
	if !utils.LireJSON(c, &d) {
		return
	}
	r, err := h.service.Creer(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c).ID, d)
	repondre(c, http.StatusCreated, r, err)
}

func (h *Handler) DeclarerPaiement(c *gin.Context) {
	var d service.Declaration
	if !utils.LireJSON(c, &d) {
		return
	}
	r, err := h.service.DeclarerPaiement(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c).ID, idDe(c), d)
	repondre(c, http.StatusCreated, r, err)
}

func (h *Handler) Annuler(c *gin.Context) {
	r, err := h.service.Annuler(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c).ID, idDe(c))
	repondre(c, http.StatusOK, r, err)
}

func repondre(c *gin.Context, statut int, r *models.ReservationDetail, err error) {
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	c.JSON(statut, r)
}

// Recu : GET /reservations/:id/recu.pdf?langue=
func (h *Handler) Recu(c *gin.Context) {
	pdf, err := h.service.Recu(c.Request.Context(), middleware.LangueDe(c), middleware.UtilisateurDe(c), idDe(c))
	utils.PDF(c, "recu-kolhome.pdf", pdf, err)
}
