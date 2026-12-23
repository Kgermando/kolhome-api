package annonce

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	service "github.com/kgermando/kolhome-api/services/annonce"
	"github.com/kgermando/kolhome-api/utils"
)

// AjouterPhoto reçoit un formulaire avec « photo » (le fichier) et « piece ».
func (h *Handler) AjouterPhoto(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.PoidsMax+1<<20)
	fichier, _, err := c.Request.FormFile("photo")
	if err != nil {
		utils.Erreur(c, http.StatusRequestEntityTooLarge, "photo_lourde", "Cette photo est absente ou trop lourde.")
		return
	}
	defer fichier.Close()
	defer c.Request.MultipartForm.RemoveAll()
	contenu, err := io.ReadAll(fichier)
	if err != nil {
		utils.Erreur(c, http.StatusBadRequest, "photo_illisible", "Cette photo est arrivée incomplète. Réessayez.")
		return
	}
	a, err := h.service.AjouterPhoto(c.Request.Context(), auteur(c), utils.ID(c, "id"), c.Request.FormValue("piece"), contenu)
	utils.Repondre(c, a, err)
}

func (h *Handler) RetirerPhoto(c *gin.Context) {
	a, err := h.service.RetirerPhoto(c.Request.Context(), auteur(c), utils.ID(c, "id"), utils.ID(c, "photo"))
	utils.Repondre(c, a, err)
}

func (h *Handler) PhotoEnPremier(c *gin.Context) {
	a, err := h.service.PhotoEnPremier(c.Request.Context(), auteur(c), utils.ID(c, "id"), utils.ID(c, "photo"))
	utils.Repondre(c, a, err)
}
