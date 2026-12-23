package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	service "github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/utils"
)

// Google reçoit le jeton donné par le bouton « Se connecter avec Google ».
func (h *Handler) Google(c *gin.Context) {
	var corps struct {
		service.ConnexionGoogle
		Appareil string `json:"appareil"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	s, err := h.service.Google(c.Request.Context(), h.google, corps.ConnexionGoogle)
	if err != nil {
		utils.Refuser(c, err)
		return
	}
	h.repondre(c, http.StatusOK, s, corps.Appareil)
}
