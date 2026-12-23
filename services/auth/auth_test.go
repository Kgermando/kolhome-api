package auth

import (
	"testing"
	"time"
)

func TestMotDePasse(t *testing.T) {
	h := hacher("kolwezi-2026")
	if !verifier("kolwezi-2026", h) || verifier("kolwezi-2027", h) || verifier("x", "abc") {
		t.Fatal("vérification incorrecte")
	}
	if h == hacher("kolwezi-2026") {
		t.Fatal("le sel doit changer à chaque fois")
	}
}

func TestLimiteurBloquePuisLibere(t *testing.T) {
	l := &limiteur{echecs: map[string][]time.Time{}}
	debut := time.Now()
	for range essaisMax {
		l.echec("a", debut)
	}
	if !l.bloque("a", debut) || l.bloque("b", debut) || l.bloque("a", debut.Add(fenetreEssais)) {
		t.Fatal("blocage incorrect")
	}
}
