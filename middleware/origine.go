package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/utils"
)

// MemeOrigine refuse les écritures lancées par un autre site avec le cookie du client (CSRF).
func MemeOrigine(origines []string) (gin.HandlerFunc, error) {
	protection := http.NewCrossOriginProtection()
	for _, o := range origines {
		if err := protection.AddTrustedOrigin(o); err != nil {
			return nil, err
		}
	}
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			utils.Erreur(c, http.StatusForbidden, "origine_refusee", "Cette demande vient d'un autre site.")
			return
		}
		c.Next()
	}, nil
}
