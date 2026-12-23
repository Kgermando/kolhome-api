package annonce

import (
	"testing"

	"github.com/kgermando/kolhome-api/models"
)

func TestAdresse(t *testing.T) {
	for attendu, s := range map[string]models.SaisieAnnonce{
		"studio-centre-ville":         {Type: "appartement", Quartier: "centre-ville"},
		"maison-1-chambre-golf":       {Type: "maison", Chambres: 1, Quartier: "golf"},
		"appartement-2-chambres-golf": {Type: "appartement", Chambres: 2, Quartier: "golf"},
	} {
		if a := adresse(s); a != attendu {
			t.Errorf("%s au lieu de %s", a, attendu)
		}
	}
}

func TestNettoyer(t *testing.T) {
	bon := models.SaisieAnnonce{Type: "maison", Nom: "  Maison   Golf ", Quartier: "golf", Chambres: 2, Capacite: 4, PrixNuitCents: 80_00, Equipements: []string{"wifi"}}
	if s, err := nettoyer(bon); err != nil || s.Nom != "Maison Golf" {
		t.Fatalf("%q, %v", s.Nom, err)
	}
	for nom, abimer := range map[string]func(*models.SaisieAnnonce){
		"prix":       func(s *models.SaisieAnnonce) { s.PrixNuitCents = 80 },
		"type":       func(s *models.SaisieAnnonce) { s.Type = "hotel" },
		"capacite":   func(s *models.SaisieAnnonce) { s.Capacite = 0 },
		"equipement": func(s *models.SaisieAnnonce) { s.Equipements = []string{"piscine"} },
	} {
		s := bon
		abimer(&s)
		if _, err := nettoyer(s); err == nil {
			t.Errorf("%s accepté", nom)
		}
	}
}
