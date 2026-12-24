// Package utilisateur expose la gestion des comptes par l'équipe.
package utilisateur

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
	service "github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }

func (h *Handler) Lister(c *gin.Context) {
	liste, err := h.service.Lister(c.Request.Context(), c.Query("role"), c.Query("recherche"))
	utils.Repondre(c, liste, err)
}

// Creer : « role » vaut « proprietaire » (par défaut) ou « equipe ».
func (h *Handler) Creer(c *gin.Context) {
	var corps struct {
		Nom       string      `json:"nom"`
		Telephone string      `json:"telephone"`
		Role      models.Role `json:"role"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	if corps.Role == "" {
		corps.Role = models.RoleProprietaire
	}
	u, motDePasse, err := h.service.CreerCompte(c.Request.Context(), corps.Role, corps.Nom, corps.Telephone)
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	middleware.PreciserJournal(c, u.ID, string(corps.Role))
	c.JSON(http.StatusCreated, gin.H{"utilisateur": u, "motDePasse": motDePasse})
}

func (h *Handler) DevenirProprietaire(c *gin.Context) {
	utils.Terminer(c, h.service.DevenirProprietaire(c.Request.Context(), utils.ID(c, "id")))
}

func (h *Handler) Reinitialiser(c *gin.Context) {
	motDePasse, err := h.service.Reinitialiser(c.Request.Context(), middleware.UtilisateurDe(c), utils.ID(c, "id"))
	utils.Repondre(c, gin.H{"motDePasse": motDePasse}, err)
}
