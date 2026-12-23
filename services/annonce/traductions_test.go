package annonce

import (
	"testing"

	"github.com/kgermando/kolhome-api/models"
)

func TestNettoyerTraduction(t *testing.T) {
	cas := []struct {
		saisie models.SaisieTraduction
		code   string
	}{
		{models.SaisieTraduction{}, ""},
		{models.SaisieTraduction{Nom: "  ", Description: "Quiet flat"}, "nom_annonce_invalide"},
		{models.SaisieTraduction{Nom: "Ab"}, "nom_annonce_invalide"},
		{models.SaisieTraduction{Nom: "  Quiet   flat in Golf "}, ""},
	}
	for _, c := range cas {
		got, err := nettoyerTraduction(c.saisie)
		code := ""
		if m, ok := err.(models.ErreurMetier); ok {
			code = m.Code
		}
		if code != c.code {
			t.Errorf("%+v : %q, attendu %q", c.saisie, code, c.code)
		}
		if c.code == "" && c.saisie.Nom != "" && got.Nom != "Quiet flat in Golf" {
			t.Errorf("nom non nettoyé : %q", got.Nom)
		}
	}
}
