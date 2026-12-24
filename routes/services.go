package routes

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/config"
	depotannonce "github.com/kgermando/kolhome-api/repository/annonce"
	depotjournal "github.com/kgermando/kolhome-api/repository/journal"
	depotreglage "github.com/kgermando/kolhome-api/repository/reglage"
	depotreservation "github.com/kgermando/kolhome-api/repository/reservation"
	depotreversement "github.com/kgermando/kolhome-api/repository/reversement"
	depottableau "github.com/kgermando/kolhome-api/repository/tableau"
	depottaux "github.com/kgermando/kolhome-api/repository/taux"
	depotutilisateur "github.com/kgermando/kolhome-api/repository/utilisateur"
	"github.com/kgermando/kolhome-api/services/annonce"
	"github.com/kgermando/kolhome-api/services/auth"
	"github.com/kgermando/kolhome-api/services/google"
	"github.com/kgermando/kolhome-api/services/journal"
	"github.com/kgermando/kolhome-api/services/reglage"
	"github.com/kgermando/kolhome-api/services/reservation"
	"github.com/kgermando/kolhome-api/services/reversement"
	"github.com/kgermando/kolhome-api/services/stockage"
	"github.com/kgermando/kolhome-api/services/taux"
)

// Services sont partagés entre les routes et les tâches régulières.
type Services struct {
	Reglages        *depotreglage.Repository
	Auth            *auth.Service
	Taux            *taux.Service
	Reservations    *reservation.Service
	Annonces        *annonce.Service
	Reversements    *reversement.Service
	GestionReglages *reglage.Service
	Tableaux        *depottableau.Repository
	Google          *google.Verificateur
	Stockage        stockage.Stockage
	Journal         *journal.Service
}

func NouveauxServices(cfg config.Config, db *pgxpool.Pool, st stockage.Stockage) Services {
	reglages := depotreglage.New(db)
	t := taux.New(depottaux.New(db))
	return Services{
		Reglages:        reglages,
		Auth:            auth.New(depotutilisateur.New(db)),
		Taux:            t,
		Reservations:    reservation.New(depotreservation.New(db), reglages, t, cfg.Demo),
		Annonces:        annonce.New(depotannonce.New(db), st),
		Reversements:    reversement.New(depotreversement.New(db)),
		GestionReglages: reglage.New(reglages),
		Tableaux:        depottableau.New(db),
		Google:          google.New(cfg.GoogleClientID),
		Stockage:        st,
		Journal:         journal.New(depotjournal.New(db)),
	}
}
