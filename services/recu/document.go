// Package recu fabrique les reçus PDF : reçu de réservation pour le client, relevé de versement pour le propriétaire.
package recu

import (
	"bytes"

	"github.com/go-pdf/fpdf"
)

// Couleurs de la charte : encre et or.
var (
	encre = [3]int{0x14, 0x20, 0x2c}
	or    = [3]int{0xf2, 0x6b, 0x1d}
	doux  = [3]int{90, 98, 108}
)

const (
	marge   = 18.0
	largeur = 210 - 2*marge
)

// document A4 avec l'en-tête KolHome. Les polices de base du PDF couvrent le français, l'anglais et le swahili.
type document struct {
	pdf *fpdf.Fpdf
	tr  func(string) string
}

func nouveau(titre, pied string) *document {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(marge, marge, marge)
	pdf.SetAutoPageBreak(true, 22)
	pdf.SetTitle(titre, true)
	pdf.SetAuthor("KolHome", true)
	pdf.SetCreator("KolHome", true)
	d := &document{pdf: pdf, tr: pdf.UnicodeTranslatorFromDescriptor("")}
	pdf.SetFooterFunc(func() {
		pdf.SetY(-16)
		d.couleur(doux)
		pdf.SetFont("Helvetica", "", 8)
		pdf.MultiCell(largeur, 4, d.tr(pied), "", "C", false)
	})
	pdf.AddPage()
	pdf.SetFont("Times", "B", 22)
	d.couleur(encre)
	pdf.CellFormat(pdf.GetStringWidth("Kol"), 10, "Kol", "", 0, "L", false, 0, "")
	pdf.SetFont("Times", "I", 22)
	d.couleur(or)
	pdf.CellFormat(0, 10, "Home", "", 1, "L", false, 0, "")
	pdf.Ln(4)
	d.couleur(encre)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 9, d.tr(titre), "", 1, "L", false, 0, "")
	pdf.SetDrawColor(or[0], or[1], or[2])
	pdf.SetLineWidth(0.6)
	pdf.Line(marge, pdf.GetY()+1, marge+largeur, pdf.GetY()+1)
	pdf.Ln(5)
	return d
}

func (d *document) couleur(c [3]int) { d.pdf.SetTextColor(c[0], c[1], c[2]) }

// ligne : libellé à gauche, valeur à droite.
func (d *document) ligne(libelle, valeur string, gras bool) {
	d.couleur(doux)
	d.pdf.SetFont("Helvetica", "", 10)
	d.pdf.CellFormat(60, 7, d.tr(libelle), "", 0, "L", false, 0, "")
	d.couleur(encre)
	style := ""
	if gras {
		style = "B"
	}
	d.pdf.SetFont("Helvetica", style, 10)
	d.pdf.MultiCell(largeur-60, 7, d.tr(valeur), "", "L", false)
}

func (d *document) section(titre string) {
	d.pdf.Ln(3)
	d.couleur(encre)
	d.pdf.SetFont("Helvetica", "B", 12)
	d.pdf.CellFormat(0, 8, d.tr(titre), "", 1, "L", false, 0, "")
}

// tableau : colonnes de largeurs données (mm). Les montants sont alignés à droite.
func (d *document) tableau(entetes []string, largeurs []float64, droite []bool, lignes [][]string) {
	alignement := func(i int) string {
		if droite[i] {
			return "R"
		}
		return "L"
	}
	d.pdf.SetFont("Helvetica", "B", 9)
	d.pdf.SetFillColor(0xf4, 0xef, 0xe7)
	d.couleur(encre)
	for i, e := range entetes {
		d.pdf.CellFormat(largeurs[i], 7, d.tr(e), "B", 0, alignement(i), true, 0, "")
	}
	d.pdf.Ln(-1)
	d.pdf.SetFont("Helvetica", "", 9)
	for _, l := range lignes {
		for i, v := range l {
			d.pdf.CellFormat(largeurs[i], 7, d.tr(v), "B", 0, alignement(i), false, 0, "")
		}
		d.pdf.Ln(-1)
	}
}

func (d *document) texte(t string) {
	d.couleur(doux)
	d.pdf.SetFont("Helvetica", "", 9)
	d.pdf.MultiCell(largeur, 5, d.tr(t), "", "L", false)
}

func (d *document) octets() ([]byte, error) {
	var b bytes.Buffer
	err := d.pdf.Output(&b)
	return b.Bytes(), err
}
