package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/journal"
	"github.com/kgermando/kolhome-api/services/journal"
)

const (
	cleCibleJournal  = "journal_cible"
	cleDetailJournal = "journal_detail"
)

// PreciserJournal complète la ligne du journal : le compte ou l'objet visé quand l'adresse
// ne le donne pas (création), et une précision courte (nouveau rôle, « desactive »…).
func PreciserJournal(c *gin.Context, cible uuid.UUID, detail string) {
	if cible != uuid.Nil {
		c.Set(cleCibleJournal, cible)
	}
	c.Set(cleDetailJournal, detail)
}

// Routes de connexion écrites au journal même sans compte reconnu (tentatives refusées).
var connexions = map[string]bool{"/auth/connexion": true, "/auth/google": true}

// DefinirUtilisateur indique le compte d'une requête qui ne passe pas par Connecte
// (connexion, inscription, déconnexion), pour que le journal sache qui a agi.
func DefinirUtilisateur(c *gin.Context, u models.Utilisateur) {
	c.Set(cleUtilisateur, u)
}

// Tracer écrit au journal chaque écriture (POST, PUT, PATCH, DELETE) d'un compte connecté,
// et chaque tentative de connexion. Les lectures ne sont pas écrites.
func Tracer(s *journal.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			return
		}
		route := strings.TrimPrefix(c.FullPath(), "/api/v1")
		if route == "" {
			return
		}
		n := depot.Nouvelle{Action: c.Request.Method + " " + route, Statut: c.Writer.Status(), IP: c.ClientIP()}
		if v, ok := c.Get(cleUtilisateur); ok {
			id := v.(models.Utilisateur).ID
			n.Auteur = &id
		} else if !connexions[route] {
			return
		}
		if id, err := uuid.Parse(c.Param("id")); err == nil {
			n.Cible = &id
		}
		if v, ok := c.Get(cleCibleJournal); ok {
			id := v.(uuid.UUID)
			n.Cible = &id
		}
		n.Detail = c.GetString(cleDetailJournal)
		s.Noter(c.Request.Context(), n)
	}
}
