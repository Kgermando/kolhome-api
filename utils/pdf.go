package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// PDF envoie un document à télécharger, jamais gardé en cache : il contient des données personnelles.
func PDF(c *gin.Context, nomFichier string, contenu []byte, err error) {
	if err != nil {
		Refuser(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+nomFichier+`"`)
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "application/pdf", contenu)
}
