package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/kgermando/kolhome-api/config"
	"github.com/kgermando/kolhome-api/database"
	"github.com/kgermando/kolhome-api/routes"
	"github.com/kgermando/kolhome-api/services/demo"
	"github.com/kgermando/kolhome-api/services/stockage"
	"github.com/kgermando/kolhome-api/services/taches"
)

func main() {
	if err := demarrer(); err != nil {
		slog.Error("arrêt de l'API", "erreur", err)
		os.Exit(1)
	}
}

func demarrer() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	cfg, err := config.Charger()
	if err != nil {
		return err
	}

	ctx, arreter := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer arreter()

	db, err := database.Connecter(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrer(ctx, db); err != nil {
		return err
	}

	st, err := stockage.New(stockage.Config{Dossier: cfg.MediasDir, B2: cfg.B2, Production: cfg.Production()})
	if err != nil {
		return err
	}
	if _, absent := st.(stockage.Absent); absent {
		slog.Warn("stockage des photos", "lieu", st.Nom(), "solution", "renseigner B2_ENDPOINT, B2_BUCKET, B2_KEY_ID et B2_APPLICATION_KEY")
	} else {
		slog.Info("stockage des photos", "lieu", st.Nom())
	}

	if cfg.Demo {
		if err := demo.Preparer(ctx, db, st); err != nil {
			return err
		}
	}

	services := routes.NouveauxServices(cfg, db, st)
	if err := services.Auth.PremierAdmin(ctx, cfg.AdminNom, cfg.AdminTelephone, cfg.AdminMotDePasse); err != nil {
		return err
	}
	routeur, err := routes.Setup(cfg, db, services)
	if err != nil {
		return err
	}
	taches.Lancer(ctx,
		// Un seul taux par jour : l'essai de chaque heure s'arrête dès que celui du jour est enregistré.
		taches.Tache{Nom: "taux BCC", Tous: time.Hour, Faire: services.Taux.Actualiser},
		taches.Tache{Nom: "réservations expirées", Tous: time.Minute, Faire: services.Reservations.Expirer},
		taches.Tache{Nom: "sessions terminées", Tous: time.Hour, Faire: services.Auth.Nettoyer},
	)

	serveur := &http.Server{Addr: ":" + cfg.Port, Handler: routeur, ReadHeaderTimeout: 10 * time.Second}

	echec := make(chan error, 1)
	go func() { echec <- serveur.ListenAndServe() }()
	slog.Info("API KolHome démarrée", "port", cfg.Port, "env", cfg.Env)

	select {
	case err := <-echec:
		return err
	case <-ctx.Done():
	}
	slog.Info("arrêt en cours")
	ctxArret, annuler := context.WithTimeout(context.Background(), 10*time.Second)
	defer annuler()
	return serveur.Shutdown(ctxArret)
}
