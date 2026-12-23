package reservation

import (
	"testing"
	"time"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

var reglages = models.Reglages{AcomptePct: 50, RemboursementTotalHeures: 168, RemboursementPartielHeures: 48, RemboursementPartielPct: 50, HeureArrivee: 14}

func TestRemboursementSelonLeTempsRestant(t *testing.T) {
	r := models.Reservation{Statut: models.Confirmee, Arrivee: "2027-01-20"}
	paye := []models.Paiement{{Type: "acompte", Statut: "confirme", Montant: models.Montant{Cents: 100_00}}}
	arrivee := time.Date(2027, 1, 20, 14, 0, 0, 0, utils.Kolwezi)
	for avant, voulu := range map[time.Duration]int64{
		168 * time.Hour: 100_00, 167 * time.Hour: 50_00, 48 * time.Hour: 50_00, 47 * time.Hour: 0,
	} {
		if a := annulation(r, paye, reglages, arrivee.Add(-avant)); !a.Possible || a.RemboursementCents != voulu {
			t.Errorf("%v avant : %+v, attendu %d", avant, a, voulu)
		}
	}
	if annulation(r, paye, reglages, arrivee).Possible {
		t.Error("annulation impossible une fois le séjour commencé")
	}
	paye[0].Statut = "a_verifier"
	if annulation(r, paye, reglages, arrivee.Add(-200*time.Hour)).Possible {
		t.Error("annulation impossible pendant la vérification d'un paiement")
	}
}

func TestSejour(t *testing.T) {
	auj := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	for _, p := range []models.Periode{{Debut: "2026-12-20", Fin: "2026-12-22"}, {Debut: "2026-12-22", Fin: "2026-12-22"}, {Debut: "2026-12-22", Fin: "2027-06-01"}, {Debut: "2028-12-22", Fin: "2028-12-23"}, {Debut: "x", Fin: ""}} {
		if _, err := lireSejour(p, auj); err == nil {
			t.Errorf("%+v aurait dû être refusé", p)
		}
	}
	demain, _ := lireSejour(models.Periode{Debut: "2026-12-22", Fin: "2026-12-25"}, auj)
	apres, _ := lireSejour(models.Periode{Debut: "2026-12-23", Fin: "2026-12-25"}, auj)
	if demain.nuits != 3 || !demain.toutDeSuite || apres.toutDeSuite {
		t.Errorf("%+v %+v", demain, apres)
	}
}
