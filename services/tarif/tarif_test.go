package tarif

import "testing"

func TestCalculer(t *testing.T) {
	r := Calculer(Entree{PrixNuitCents: 80_00, Nuits: 3, CommissionBps: 1500, AcomptePct: 50, VendeurE4: 23_181_300})
	if r.Total.Cents != 240_00 || r.Acompte.Cents != 120_00 || r.Solde.Cents != 120_00 {
		t.Errorf("dollars : %+v", r)
	}
	if r.CommissionCents != 36_00 || r.PartProprietaire != 204_00 {
		t.Errorf("commission %d, part %d", r.CommissionCents, r.PartProprietaire)
	}
	if *r.Total.CDF != 556_352 || *r.Acompte.CDF != 278_176 { // 240 × 2 318,13 = 556 351,2
		t.Errorf("francs : total %d, acompte %d", *r.Total.CDF, *r.Acompte.CDF)
	}
}

func TestLesPartiesFontLeTotal(t *testing.T) {
	for prix := int64(1); prix < 20_000; prix += 37 {
		r := Calculer(Entree{PrixNuitCents: prix, Nuits: 3, CommissionBps: 1755, AcomptePct: 50, VendeurE4: 23_181_300})
		if r.Acompte.Cents+r.Solde.Cents != r.Total.Cents || r.CommissionCents+r.PartProprietaire != r.Total.Cents ||
			*r.Acompte.CDF+*r.Solde.CDF != *r.Total.CDF {
			t.Fatalf("prix %d : %+v", prix, r)
		}
	}
}

func TestSansTauxPasDeFrancs(t *testing.T) {
	if r := Calculer(Entree{PrixNuitCents: 100, Nuits: 1, AcomptePct: 100}); r.Total.CDF != nil || r.Solde.Cents != 0 {
		t.Errorf("%+v", r)
	}
}
