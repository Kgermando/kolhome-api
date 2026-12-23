package taux

import (
	"os"
	"strings"
	"testing"

	"github.com/kgermando/kolhome-api/models"
)

func TestExtraire(t *testing.T) {
	f, err := os.Open("testdata/bcc.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	obtenu, err := extraire(f)
	if err != nil {
		t.Fatal(err)
	}
	if obtenu != (models.Taux{Jour: "2026-12-21", MoyenE4: 22_670_000, VendeurE4: 23_181_300}) {
		t.Errorf("obtenu %+v", obtenu)
	}
}

func TestPageInattendueRefusee(t *testing.T) {
	for _, page := range []string{"", "<p>Maintenance 21/12/2026</p>", "<table><tr><th>Code</th></tr><tr><td>USD</td></tr></table>"} {
		if _, err := extraire(strings.NewReader(page)); err == nil {
			t.Errorf("une erreur était attendue pour %q", page)
		}
	}
}

func TestAnormal(t *testing.T) {
	hier := &models.Taux{VendeurE4: 100_0000}
	for valeur, voulu := range map[int64]bool{105_0000: false, 105_0001: true, 95_0000: false, 94_9999: true} {
		if anormal(hier, models.Taux{VendeurE4: valeur}) != voulu {
			t.Errorf("%d : attendu %v", valeur, voulu)
		}
	}
	if anormal(nil, *hier) {
		t.Error("le premier taux doit être accepté")
	}
}
