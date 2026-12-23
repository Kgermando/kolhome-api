// Package parametre expose les réglages utiles au site : règles d'annulation, comptes marchands, WhatsApp.
package parametre

import (
	"net/http"

	"github.com/gin-gonic/gin"

	depot "github.com/kgermando/kolhome-api/repository/reglage"
	"github.com/kgermando/kolhome-api/utils"
)

type Handler struct {
	depot *depot.Repository
	// googleClientID est public : le bouton Google du site en a besoin.
	googleClientID string
}

func New(d *depot.Repository, googleClientID string) *Handler {
	return &Handler{depot: d, googleClientID: googleClientID}
}

func (h *Handler) Montrer(c *gin.Context) {
	reglages, err := h.depot.Lire(c.Request.Context())
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	operateurs, err := h.depot.Operateurs(c.Request.Context())
	if err != nil {
		utils.ErreurInterne(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=60")
	c.JSON(http.StatusOK, gin.H{"reglages": reglages, "operateurs": operateurs, "googleClientId": h.googleClientID})
}
