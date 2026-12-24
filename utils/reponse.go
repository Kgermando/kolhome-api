// Package utils regroupe de petits outils génériques.
package utils

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CleCodeErreur garde le code de l'erreur renvoyée, pour le journal des requêtes.
const CleCodeErreur = "code_erreur"

// Erreur renvoie une erreur JSON. Le code est stable : les applications
// s'appuient dessus pour afficher leur propre message traduit.
func Erreur(c *gin.Context, statut int, code, message string) {
	c.Set(CleCodeErreur, code)
	c.AbortWithStatusJSON(statut, gin.H{"erreur": gin.H{"code": code, "message": message}})
}

// ErreurInterne journalise la cause sans la montrer au client.
func ErreurInterne(c *gin.Context, err error) {
	slog.Error("erreur interne", "methode", c.Request.Method, "chemin", c.Request.URL.Path, "erreur", err)
	Erreur(c, http.StatusInternalServerError, "erreur_interne", "Une erreur est survenue. Réessayez plus tard.")
}
