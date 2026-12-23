// Package sitemap construit le plan du site pour les moteurs de recherche.
package sitemap

import (
	"context"
	"encoding/xml"
	"slices"
	"time"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/logement"
)

type source interface {
	FichesSitemap(ctx context.Context) ([]depot.PageSitemap, error)
	QuartiersSitemap(ctx context.Context) ([]depot.PageSitemap, error)
}

type Service struct {
	source source
	site   string
	// langues dont l'interface est relue ; les autres pages sont en noindex.
	langues []models.Langue
}

func New(s source, site string, langues []models.Langue) *Service {
	return &Service{source: s, site: site, langues: langues}
}

func (s *Service) Generer(ctx context.Context) ([]byte, error) {
	quartiers, err := s.source.QuartiersSitemap(ctx)
	if err != nil {
		return nil, err
	}
	fiches, err := s.source.FichesSitemap(ctx)
	if err != nil {
		return nil, err
	}
	doc := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml"}
	doc.ajouter(s, "", s.langues, time.Time{})
	doc.ajouter(s, "logements", s.langues, time.Time{})
	doc.ajouter(s, "contact", s.langues, time.Time{})
	for _, q := range quartiers {
		doc.ajouter(s, "kolwezi/"+q.Slug, q.Langues, q.ModifieeLe)
	}
	for _, f := range fiches {
		doc.ajouter(s, "logement/"+f.Slug, f.Langues, f.ModifieeLe)
	}
	corps, err := xml.Marshal(doc)
	return append([]byte(xml.Header), corps...), err
}

func (s *Service) indexables(langues []models.Langue) []models.Langue {
	var gardees []models.Langue
	for _, l := range s.langues {
		if slices.Contains(langues, l) {
			gardees = append(gardees, l)
		}
	}
	return gardees
}
