package taux

import (
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

var date = regexp.MustCompile(`\b\d{2}/\d{2}/\d{4}\b`)

// extraire repère les colonnes par leur titre, pas par leur position.
func extraire(page io.Reader) (models.Taux, error) {
	doc, err := html.Parse(page)
	if err != nil {
		return models.Taux{}, err
	}
	var (
		t        models.Taux
		colonnes = map[string]int{}
	)
	for n := range doc.Descendants() {
		if n.Type == html.TextNode && t.Jour == "" && !dansScript(n) {
			if j, err := time.Parse("02/01/2006", date.FindString(n.Data)); err == nil {
				t.Jour = j.Format(utils.FormatJour)
			}
		}
		if n.Type != html.ElementNode || n.Data != "tr" {
			continue
		}
		cellules := cellules(n)
		if len(colonnes) == 0 {
			for i, titre := range cellules {
				colonnes[titre] = i
			}
			continue
		}
		if cellules[0] == "USD" && t.MoyenE4 == 0 {
			t.MoyenE4 = nombreE4(cellules, colonnes, "Moyen")
			t.VendeurE4 = nombreE4(cellules, colonnes, "Vente")
		}
	}
	if t.Jour == "" || t.MoyenE4 <= 0 || t.VendeurE4 < t.MoyenE4 {
		return models.Taux{}, errPageChangee
	}
	return t, nil
}

func cellules(ligne *html.Node) []string {
	textes := []string{}
	for c := range ligne.ChildNodes() {
		if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
			textes = append(textes, texte(c))
		}
	}
	if len(textes) == 0 {
		return []string{""}
	}
	return textes
}

func texte(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
		}
	}
	return strings.TrimSpace(b.String())
}

func dansScript(n *html.Node) bool {
	return n.Parent != nil && (n.Parent.Data == "script" || n.Parent.Data == "style")
}

// nombreE4 lit « 2 318,1300 » en dix-millièmes, sans passer par un nombre à virgule.
func nombreE4(cellules []string, colonnes map[string]int, titre string) int64 {
	i, ok := colonnes[titre]
	if !ok || i >= len(cellules) {
		return 0
	}
	brut := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, cellules[i])
	entier, decimales, _ := strings.Cut(brut, ",")
	if len(decimales) > 4 {
		return 0
	}
	n, err := strconv.ParseInt(entier+decimales+strings.Repeat("0", 4-len(decimales)), 10, 64)
	if err != nil {
		return 0
	}
	return n
}
