package reservation

import (
	"time"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/services/tarif"
	"github.com/kgermando/kolhome-api/utils"
)

const (
	nuitsMax     = 90
	horizonJours = 365
)

type sejour struct {
	arrivee, depart time.Time
	nuits           int
	// soldeAvant est la veille de l'arrivée.
	soldeAvant time.Time
	// toutDeSuite : arrivée aujourd'hui ou demain, il n'y a plus le temps de payer en deux fois.
	toutDeSuite bool
}

func lireSejour(p models.Periode, aujourdhui time.Time) (sejour, error) {
	arrivee, err1 := time.Parse(utils.FormatJour, p.Debut)
	depart, err2 := time.Parse(utils.FormatJour, p.Fin)
	switch {
	case err1 != nil || err2 != nil:
		return sejour{}, models.Invalide("dates_invalides", "Choisissez une date d'arrivée et une date de départ.")
	case arrivee.Before(aujourdhui):
		return sejour{}, models.Invalide("date_passee", "La date d'arrivée est déjà passée.")
	case !depart.After(arrivee):
		return sejour{}, models.Invalide("depart_avant_arrivee", "Le départ doit être après l'arrivée.")
	case arrivee.After(aujourdhui.AddDate(0, 0, horizonJours)):
		return sejour{}, models.Invalide("trop_loin", "On peut réserver jusqu'à un an à l'avance.")
	}
	s := sejour{arrivee: arrivee, depart: depart, nuits: int(depart.Sub(arrivee).Hours() / 24), soldeAvant: arrivee.AddDate(0, 0, -1)}
	if s.nuits > nuitsMax {
		return sejour{}, models.Invalide("sejour_trop_long", "Un séjour dure 90 nuits au maximum. Contactez-nous pour plus.")
	}
	s.toutDeSuite = !s.soldeAvant.After(aujourdhui)
	return s, nil
}

func calculer(s sejour, prixNuitCents int64, commissionBps int, r models.Reglages, t *models.Taux) tarif.Tarif {
	e := tarif.Entree{PrixNuitCents: prixNuitCents, Nuits: s.nuits, CommissionBps: commissionBps, AcomptePct: r.AcomptePct}
	if s.toutDeSuite {
		e.AcomptePct = 100
	}
	if t != nil {
		e.VendeurE4 = t.VendeurE4
	}
	return tarif.Calculer(e)
}
