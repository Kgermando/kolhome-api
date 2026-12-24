package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	service "github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) Inscrire(c *gin.Context) {
	var corps struct {
		service.Inscription
		Appareil string `json:"appareil"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	s, err := h.service.Inscrire(c.Request.Context(), corps.Inscription)
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	h.repondre(c, http.StatusCreated, s, corps.Appareil)
}

func (h *Handler) Connecter(c *gin.Context) {
	var corps struct {
		Telephone  string `json:"telephone"`
		MotDePasse string `json:"motDePasse"`
		Appareil   string `json:"appareil"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	s, err := h.service.Connecter(c.Request.Context(), corps.Telephone, corps.MotDePasse)
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	h.repondre(c, http.StatusOK, s, corps.Appareil)
}

func (h *Handler) Deconnecter(c *gin.Context) {
	// Le compte est lu avant de fermer la session, pour le journal.
	if u, err := h.service.Reconnaitre(c.Request.Context(), middleware.Jeton(c)); err == nil && u != nil {
		middleware.DefinirUtilisateur(c, *u)
	}
	if err := h.service.Deconnecter(c.Request.Context(), middleware.Jeton(c)); err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	h.poserCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// Moi renvoie le compte connecté, ou null : ne pas être connecté n'est pas une erreur.
func (h *Handler) Moi(c *gin.Context) {
	u, err := h.service.Reconnaitre(c.Request.Context(), middleware.Jeton(c))
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"utilisateur": u})
}
