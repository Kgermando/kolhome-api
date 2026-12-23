package sitemap

import (
	"encoding/xml"
	"slices"
	"time"

	"github.com/kgermando/kolhome-api/models"
)

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	NS      string   `xml:"xmlns,attr"`
	XHTML   string   `xml:"xmlns:xhtml,attr"`
	URLs    []page   `xml:"url"`
}

type page struct {
	Loc         string `xml:"loc"`
	LastMod     string `xml:"lastmod,omitempty"`
	Alternatifs []lien `xml:"xhtml:link"`
}

type lien struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

// ajouter écrit une entrée par langue indexable, chacune citant les autres.
func (u *urlset) ajouter(s *Service, chemin string, langues []models.Langue, modifieeLe time.Time) {
	langues = s.indexables(langues)
	adresse := func(l models.Langue) string { return s.site + "/" + string(l) + "/" + chemin }

	var liens []lien
	for _, l := range langues {
		liens = append(liens, lien{"alternate", string(l), adresse(l)})
	}
	if slices.Contains(langues, models.Francais) {
		liens = append(liens, lien{"alternate", "x-default", adresse(models.Francais)})
	}
	for _, l := range langues {
		p := page{Loc: adresse(l), Alternatifs: liens}
		if !modifieeLe.IsZero() {
			p.LastMod = modifieeLe.UTC().Format(time.RFC3339)
		}
		u.URLs = append(u.URLs, p)
	}
}
