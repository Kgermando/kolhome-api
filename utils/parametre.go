package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ID renvoie un UUID nul, donc introuvable, si l'adresse est incorrecte.
func ID(c *gin.Context, nom string) uuid.UUID {
	id, _ := uuid.Parse(c.Param(nom))
	return id
}

// Repondre envoie la valeur, ou l'erreur s'il y en a une.
func Repondre(c *gin.Context, valeur any, err error) {
	if err != nil {
		Refuser(c, err)
		return
	}
	c.JSON(http.StatusOK, valeur)
}

// Terminer répond 204, ou l'erreur s'il y en a une.
func Terminer(c *gin.Context, err error) {
	if err != nil {
		Refuser(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
