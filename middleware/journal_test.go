package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/utils"
)

func TestJournal(t *testing.T) {
	var sortie bytes.Buffer
	ancien := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&sortie, nil)))
	defer slog.SetDefault(ancien)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Journal)
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/api/v1/logements", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/api/v1/auth/connexion", func(c *gin.Context) {
		utils.Erreur(c, http.StatusUnauthorized, "identifiants_incorrects", "")
	})

	appeler := func(methode, adresse string) string {
		sortie.Reset()
		req := httptest.NewRequest(methode, adresse, nil)
		req.Header.Set("X-Forwarded-For", "41.243.0.1, 10.0.0.1")
		r.ServeHTTP(httptest.NewRecorder(), req)
		return sortie.String()
	}

	if ligne := appeler("GET", "/health"); ligne != "" {
		t.Errorf("santé réussie : rien attendu, obtenu %q", ligne)
	}
	ligne := appeler("GET", "/api/v1/logements?quartier=biashara")
	for _, attendu := range []string{"level=INFO", "methode=GET", "chemin=/api/v1/logements", "statut=200", "ip=41.243.0.1", `parametres="quartier=biashara"`, "taille=0"} {
		if !strings.Contains(ligne, attendu) {
			t.Errorf("%q absent de %q", attendu, ligne)
		}
	}
	ligne = appeler("POST", "/api/v1/auth/connexion?secret=x")
	for _, attendu := range []string{"level=WARN", "statut=401", "erreur=identifiants_incorrects"} {
		if !strings.Contains(ligne, attendu) {
			t.Errorf("%q absent de %q", attendu, ligne)
		}
	}
	if strings.Contains(ligne, "secret") {
		t.Errorf("les paramètres de connexion ne doivent pas être écrits : %q", ligne)
	}
}
