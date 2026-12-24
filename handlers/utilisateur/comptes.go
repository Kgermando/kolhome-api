package utilisateur

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Comptes : ?role=client|proprietaire|equipe|admin, ?statut=actifs|desactives, ?recherche=, ?page=.
func (h *Handler) Comptes(c *gin.Context) {
	page, ok := utils.Page(c)
	if !ok {
		utils.Erreur(c, http.StatusBadRequest, "page_invalide", "Ce numéro de page est incorrect.")
		return
	}
	liste, err := h.service.ListerComptes(c.Request.Context(), c.Query("role"), c.Query("statut"), c.Query("recherche"), page)
	utils.Repondre(c, liste, err)
}

func (h *Handler) ChangerRole(c *gin.Context) {
	var corps struct {
		Role models.Role `json:"role"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	middleware.PreciserJournal(c, uuid.Nil, string(corps.Role))
	utils.Terminer(c, h.service.ChangerRole(c.Request.Context(), middleware.UtilisateurDe(c), utils.ID(c, "id"), corps.Role))
}

func (h *Handler) ChangerActif(c *gin.Context) {
	var corps struct {
		Actif *bool `json:"actif"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	if corps.Actif == nil {
		utils.Erreur(c, http.StatusBadRequest, "requete_invalide", "Les informations envoyées sont incorrectes.")
		return
	}
	middleware.PreciserJournal(c, uuid.Nil, map[bool]string{true: "active", false: "desactive"}[*corps.Actif])
	utils.Terminer(c, h.service.ChangerActif(c.Request.Context(), middleware.UtilisateurDe(c), utils.ID(c, "id"), *corps.Actif))
}
