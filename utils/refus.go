package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
)

// Refuser répond à une erreur de service : refus prévu ou panne.
func Refuser(c *gin.Context, err error) {
	var metier models.ErreurMetier
	if errors.As(err, &metier) {
		Erreur(c, metier.Statut, metier.Code, metier.Message)
		return
	}
	ErreurInterne(c, err)
}

const corpsMax = 16 << 10

// LireJSON remplit cible, ou répond 400 et renvoie faux.
func LireJSON(c *gin.Context, cible any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, corpsMax)
	if err := c.ShouldBindJSON(cible); err != nil {
		Erreur(c, http.StatusBadRequest, "requete_invalide", "Les informations envoyées sont incorrectes.")
		return false
	}
	return true
}
