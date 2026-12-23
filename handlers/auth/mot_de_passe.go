package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/utils"
)

func (h *Handler) ChangerMotDePasse(c *gin.Context) {
	var corps struct {
		Ancien  string `json:"ancien"`
		Nouveau string `json:"nouveau"`
	}
	if !utils.LireJSON(c, &corps) {
		return
	}
	utils.Terminer(c, h.service.ChangerMotDePasse(c.Request.Context(), middleware.UtilisateurDe(c), middleware.Jeton(c), corps.Ancien, corps.Nouveau))
}
