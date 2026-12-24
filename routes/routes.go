// Package routes construit le routeur et déclare toutes les routes.
package routes

import (
	"net/http"
	"slices"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/config"
	"github.com/kgermando/kolhome-api/handlers/auth"
	"github.com/kgermando/kolhome-api/handlers/health"
	"github.com/kgermando/kolhome-api/handlers/logement"
	"github.com/kgermando/kolhome-api/handlers/media"
	"github.com/kgermando/kolhome-api/handlers/parametre"
	"github.com/kgermando/kolhome-api/handlers/quartier"
	"github.com/kgermando/kolhome-api/handlers/reservation"
	"github.com/kgermando/kolhome-api/handlers/sitemap"
	"github.com/kgermando/kolhome-api/handlers/taux"
	"github.com/kgermando/kolhome-api/middleware"
	"github.com/kgermando/kolhome-api/utils"
)

func Setup(cfg config.Config, db *pgxpool.Pool, s Services) (*gin.Engine, error) {
	if cfg.Production() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.Journal, gin.Recovery())
	// Aucun proxy n'est cru par défaut. Avec TRUST_PROXY=true, l'IP du visiteur vient
	// de X-Real-IP, posé par le serveur du site qui relaie les requêtes.
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	if cfg.TrustProxy {
		r.TrustedPlatform = "X-Real-IP"
	}
	if len(cfg.CORSOrigines) > 0 {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.CORSOrigines,
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
			AllowHeaders:     []string{"Content-Type", "Authorization"},
			AllowCredentials: true,
		}))
	}
	r.NoRoute(func(c *gin.Context) {
		utils.Erreur(c, http.StatusNotFound, "introuvable", "Cette adresse n'existe pas.")
	})

	sante := health.New(db).Verifier
	r.GET("/health", sante)
	r.GET("/healthz", sante)
	r.GET("/sitemap.xml", sitemap.New(cfg, db).Montrer)
	photos := media.New(s.Stockage)
	r.GET("/medias/*cle", photos.Montrer)
	r.HEAD("/medias/*cle", photos.Montrer)

	// L'adresse du site est toujours acceptée : ses formulaires passent par le relais du site.
	memeOrigine, err := middleware.MemeOrigine(slices.Concat(cfg.CORSOrigines, []string{cfg.SiteURL}))
	if err != nil {
		return nil, err
	}
	v1 := r.Group("/api/v1", memeOrigine, middleware.Langue, middleware.Tracer(s.Journal))
	v1.GET("/quartiers", quartier.New(db).Lister)

	logements := logement.New(db, cfg.Demo)
	v1.GET("/logements", logements.Lister)
	v1.GET("/logements/:slug", logements.Montrer)

	v1.GET("/taux", taux.New(s.Taux).Montrer)
	v1.GET("/parametres", parametre.New(s.Reglages, cfg.GoogleClientID).Montrer)

	comptes := auth.New(s.Auth, cfg.Production(), s.Google)
	v1.POST("/auth/inscription", comptes.Inscrire)
	v1.POST("/auth/connexion", comptes.Connecter)
	v1.POST("/auth/google", comptes.Google)
	v1.POST("/auth/deconnexion", comptes.Deconnecter)
	v1.GET("/auth/moi", comptes.Moi)
	v1.PUT("/auth/mot-de-passe", middleware.Connecte(s.Auth), comptes.ChangerMotDePasse)

	reservations := reservation.New(s.Reservations)
	v1.GET("/logements/:slug/dates-prises", reservations.DatesPrises)
	v1.GET("/logements/:slug/devis", reservations.Devis)

	client := v1.Group("/reservations", middleware.Connecte(s.Auth))
	client.GET("", reservations.Lister)
	client.POST("", reservations.Creer)
	client.GET("/:id", reservations.Montrer)
	client.GET("/:id/recu.pdf", reservations.Recu)
	client.POST("/:id/paiements", reservations.DeclarerPaiement)
	client.POST("/:id/annulation", reservations.Annuler)
	admin(v1, s)
	proprietaire(v1, s)
	return r, nil
}
