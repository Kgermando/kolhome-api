package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Journal écrit une ligne par requête : méthode, chemin, statut, durée, taille,
// adresse du visiteur, compte connecté et code d'erreur s'il y en a un.
// Niveau INFO si tout va bien, WARN pour un refus (4xx), ERROR pour une panne (5xx).
// Les vérifications de santé réussies ne sont pas écrites, pour ne pas noyer le reste.
func Journal(c *gin.Context) {
	debut := time.Now()
	c.Next()

	statut := c.Writer.Status()
	chemin := c.Request.URL.Path
	if (chemin == "/health" || chemin == "/healthz") && statut == http.StatusOK {
		return
	}
	champs := []any{
		"methode", c.Request.Method,
		"chemin", chemin,
		"statut", statut,
		"duree", time.Since(debut).Round(time.Millisecond).String(),
		"taille", max(c.Writer.Size(), 0),
		"ip", adresseVisiteur(c),
	}
	// Les paramètres de connexion ne sont jamais écrits.
	if q := c.Request.URL.RawQuery; q != "" && !strings.HasPrefix(chemin, "/api/v1/auth") {
		champs = append(champs, "parametres", q)
	}
	if v, ok := c.Get(cleUtilisateur); ok {
		u := v.(models.Utilisateur)
		champs = append(champs, "compte", u.ID.String(), "role", string(u.Role))
	}
	if code := c.GetString(utils.CleCodeErreur); code != "" {
		champs = append(champs, "erreur", code)
	}

	niveau := slog.LevelInfo
	switch {
	case statut >= 500:
		niveau = slog.LevelError
	case statut >= 400:
		niveau = slog.LevelWarn
	}
	slog.Log(c.Request.Context(), niveau, "requête", champs...)
}

// adresseVisiteur sert seulement au journal : X-Forwarded-For (Railway) si présent,
// sinon l'IP vue par Gin (X-Real-IP du site quand TRUST_PROXY=true).
func adresseVisiteur(c *gin.Context) string {
	if transmis := c.GetHeader("X-Forwarded-For"); transmis != "" {
		premiere, _, _ := strings.Cut(transmis, ",")
		return strings.TrimSpace(premiere)
	}
	return c.ClientIP()
}
