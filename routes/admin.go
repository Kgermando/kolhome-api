package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/kgermando/kolhome-api/handlers/annonce"
	"github.com/kgermando/kolhome-api/handlers/journal"
	"github.com/kgermando/kolhome-api/handlers/reglage"
	"github.com/kgermando/kolhome-api/handlers/reservation"
	"github.com/kgermando/kolhome-api/handlers/reversement"
	"github.com/kgermando/kolhome-api/handlers/tableau"
	"github.com/kgermando/kolhome-api/handlers/taux"
	"github.com/kgermando/kolhome-api/handlers/utilisateur"
	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/models"
)

// admin déclare les routes de l'équipe KolHome. Le rôle « equipe » suit les séjours, les paiements et
// les logements ; commissions, publication, versements, comptes (rôles, activation), journal, taux et
// réglages restent à l'admin.
func admin(v1 *gin.RouterGroup, s Services) {
	g := v1.Group("/admin", middleware.Connecte(s.Auth), middleware.Role(models.RoleAdmin, models.RoleEquipe))
	seulAdmin := g.Group("", middleware.Role(models.RoleAdmin))
	g.GET("/tableau", tableau.New(s.Tableaux).Admin)

	r := reservation.New(s.Reservations)
	g.GET("/reservations", r.PourEquipe)
	g.GET("/reservations/:id", r.UnePourEquipe)
	g.POST("/reservations/:id/annulation", r.AnnulerPourLeClient)
	g.GET("/paiements", r.PaiementsAVerifier)
	g.POST("/paiements/:id/confirmation", r.ConfirmerPaiement)
	g.POST("/paiements/:id/rejet", r.RejeterPaiement)
	g.GET("/remboursements", r.RemboursementsAFaire)
	g.POST("/remboursements/:id/fait", r.MarquerRembourse)

	a := annonce.New(s.Annonces)
	annonces(g, a)
	g.PUT("/logements/:id/verification", a.Verifier)
	g.PUT("/logements/:id/traductions/:langue", a.Traduire)
	seulAdmin.PUT("/logements/:id/commission", a.FixerCommission)
	seulAdmin.PUT("/logements/:id/statut", a.ChangerStatut)

	v := reversement.New(s.Reversements)
	seulAdmin.GET("/reversements", v.Tous)
	seulAdmin.GET("/reversements/:id/releve.pdf", v.Releve)
	seulAdmin.GET("/reversements/a-faire", v.AFaire)
	seulAdmin.POST("/reversements", v.Enregistrer)

	u := utilisateur.New(s.Auth)
	seulAdmin.GET("/utilisateurs", u.Lister)
	seulAdmin.POST("/utilisateurs", u.Creer)
	seulAdmin.POST("/utilisateurs/:id/proprietaire", u.DevenirProprietaire)
	seulAdmin.POST("/utilisateurs/:id/mot-de-passe", u.Reinitialiser)
	seulAdmin.GET("/comptes", u.Comptes)
	seulAdmin.PUT("/utilisateurs/:id/role", u.ChangerRole)
	seulAdmin.PUT("/utilisateurs/:id/actif", u.ChangerActif)
	seulAdmin.GET("/journal", journal.New(s.Journal).Lister)

	t := taux.New(s.Taux)
	seulAdmin.GET("/taux", t.Historique)
	seulAdmin.POST("/taux", t.Saisir)
	seulAdmin.PUT("/taux/:id", t.Decider)

	p := reglage.New(s.GestionReglages)
	seulAdmin.GET("/reglages", p.Montrer)
	seulAdmin.PUT("/reglages/whatsapp", p.ChangerWhatsApp)
	seulAdmin.PUT("/reglages/operateurs/:code", p.ChangerOperateur)
}

// annonces : routes communes à l'équipe et aux propriétaires.
func annonces(g *gin.RouterGroup, a *annonce.Handler) {
	g.GET("/logements", a.Lister)
	g.POST("/logements", a.Creer)
	g.GET("/logements/:id", a.Montrer)
	g.PUT("/logements/:id", a.Modifier)
	g.PUT("/logements/:id/prix", a.ChangerPrix)
	g.POST("/logements/:id/photos", a.AjouterPhoto)
	g.DELETE("/logements/:id/photos/:photo", a.RetirerPhoto)
	g.PUT("/logements/:id/photos/:photo/premiere", a.PhotoEnPremier)
}
