package stockage

import (
	"context"
	"errors"
	"testing"

	"github.com/kgermando/kolhome-api/models"
)

func TestNewSansB2(t *testing.T) {
	if st, _ := New(Config{Dossier: "medias"}); st.Nom() != "disque medias" {
		t.Fatalf("en local sans B2, le disque est attendu, obtenu %q", st.Nom())
	}
	st, err := New(Config{Dossier: "medias", Production: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.(Absent); !ok {
		t.Fatalf("en production sans B2, l'envoi doit être désactivé, obtenu %q", st.Nom())
	}
	var metier models.ErreurMetier
	if err := st.Ecrire(context.Background(), "ab/x.webp", nil, "image/webp"); !errors.As(err, &metier) || metier.Code != "stockage_absent" {
		t.Fatalf("erreur attendue stockage_absent, obtenu %v", err)
	}
}
