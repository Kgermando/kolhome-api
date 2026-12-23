// Package tableau expose les chiffres des tableaux de bord.
package tableau

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/middleware"
	depot "github.com/kgermando/kolhome-api/repository/tableau"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct{ depot *depot.Repository }

func New(d *depot.Repository) *Handler { return &Handler{depot: d} }

func (h *Handler) Admin(c *gin.Context) {
	t, err := h.depot.Admin(c.Request.Context())
	utils.Repondre(c, t, err)
}

func (h *Handler) Proprietaire(c *gin.Context) {
	t, err := h.depot.Proprietaire(c.Request.Context(), middleware.UtilisateurDe(c).ID)
	utils.Repondre(c, t, err)
}
