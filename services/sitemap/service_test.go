package sitemap

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/logement"
)

type fausseSource struct{}

func (fausseSource) QuartiersSitemap(context.Context) ([]depot.PageSitemap, error) { return nil, nil }
func (fausseSource) FichesSitemap(context.Context) ([]depot.PageSitemap, error) {
	return []depot.PageSitemap{{
		Slug: "maison-golf", ModifieeLe: time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC),
		Langues: []models.Langue{models.Anglais, models.Francais},
	}}, nil
}

func TestSeulesLesLanguesReluesSontAnnoncees(t *testing.T) {
	corps, err := New(fausseSource{}, "https://k.test", []models.Langue{models.Francais}).Generer(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	xml := string(corps)
	if !strings.Contains(xml, "<loc>https://k.test/fr/logement/maison-golf</loc><lastmod>2026-12-21T08:00:00Z</lastmod>") {
		t.Errorf("fiche française absente : %s", xml)
	}
	if strings.Contains(xml, "/en/") {
		t.Errorf("l'anglais n'est pas relu et ne doit pas apparaître : %s", xml)
	}
}
