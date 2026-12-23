package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/handlers/annonce"
	"github.com/kgermando/kolhome-api/handlers/reservation"
	"github.com/kgermando/kolhome-api/handlers/reversement"
	"github.com/kgermando/kolhome-api/handlers/tableau"
	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
)

// proprietaire déclare les routes de l'espace propriétaire. Chacun n'y voit que ses logements.
func proprietaire(v1 *gin.RouterGroup, s Services) {
	g := v1.Group("/proprietaire", middleware.Connecte(s.Auth), middleware.Role(models.RoleProprietaire))
	g.GET("/tableau", tableau.New(s.Tableaux).Proprietaire)
	v := reversement.New(s.Reversements)
	g.GET("/reversements", v.DuProprietaire)
	g.GET("/reversements/:id/releve.pdf", v.Releve)

	a := annonce.New(s.Annonces)
	annonces(g, a)
	g.POST("/logements/:id/envoi", a.Soumettre)

	r := reservation.New(s.Reservations)
	g.GET("/reservations", r.DuProprietaire)
	g.GET("/logements/:id/dates", r.Dates)
	g.POST("/logements/:id/dates", r.Bloquer)
	g.DELETE("/logements/:id/dates/:date", r.Debloquer)
}
