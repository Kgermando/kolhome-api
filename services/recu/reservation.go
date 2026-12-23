package recu

import (
	"fmt"
	"time"

	"github.com/kgermando/kolhome-api/models"
)

// Payee dit si un reçu a un sens : au moins un paiement confirmé par l'équipe.
func Payee(d models.ReservationDetail) bool {
	for _, p := range d.Paiements {
		if p.Statut == "confirme" {
			return true
		}
	}
	return false
}

// Reservation : reçu du client, dans sa langue. Seuls les paiements confirmés y figurent.
func Reservation(d models.ReservationDetail, client models.Utilisateur, langue models.Langue, maintenant time.Time) ([]byte, error) {
	t := textesDe(langue)
	doc := nouveau(t.titre, t.pied)

	doc.ligne(t.reference, d.Reference, true)
	doc.ligne(t.emisLe, date(maintenant, t), false)
	doc.ligne(t.statut, t.statuts[d.Statut], false)
	doc.ligne(t.client, client.Nom+" · "+client.Telephone, false)
	doc.ligne(t.logement, d.Logement.Nom+" · "+d.Logement.Quartier+", Kolwezi", false)
	nuits := nombreDeNuits(d.Arrivee, d.Depart)
	doc.ligne(t.sejour, fmt.Sprintf("%s – %s · %d %s · %d %s", jour(d.Arrivee, t), jour(d.Depart, t), nuits, t.nuits, d.Personnes, t.personnes), false)

	doc.section(t.montants)
	doc.ligne(t.prix, montant(d.Total, langue), true)
	doc.ligne(t.acompte, montant(d.Acompte, langue), false)
	if d.Solde.Cents > 0 {
		doc.ligne(t.solde, montant(d.Solde, langue)+", "+t.soldeAvant+" "+jour(d.SoldeAvant, t), false)
	}

	doc.section(t.paiements)
	var paye int64
	var lignes [][]string
	for _, p := range d.Paiements {
		if p.Statut != "confirme" {
			continue
		}
		paye += p.Montant.Cents
		valeur := dollars(p.Montant.Cents, langue)
		if p.Devise == "CDF" && p.Montant.CDF != nil {
			valeur = francs(*p.Montant.CDF, langue)
		}
		nature := t.acompteType
		if p.Type == "solde" {
			nature = t.soldeType
		}
		lignes = append(lignes, []string{date(p.DeclareLe, t), nature, operateur(p.Operateur), p.Reference, valeur})
	}
	if len(lignes) == 0 {
		doc.texte(t.aucun)
	} else {
		doc.tableau([]string{"Date", t.nature, t.moyen, t.reference, t.montant}, []float64{38, 32, 32, 40, largeur - 142},
			[]bool{false, false, false, false, true}, lignes)
	}

	var rembourse int64
	if len(d.Remboursements) > 0 {
		doc.section(t.remboursements)
		for _, r := range d.Remboursements {
			etat := t.aFaire
			if r.Statut == "fait" {
				etat = t.fait
			}
			rembourse += r.MontantCents
			doc.ligne(dollars(r.MontantCents, langue), etat, false)
		}
	}

	doc.pdf.Ln(3)
	doc.ligne(t.totalPaye, dollars(paye, langue), true)
	if reste := d.Total.Cents - paye; reste > 0 && d.Statut == models.Confirmee {
		doc.ligne(t.resteAPayer, dollars(reste, langue), true)
	}
	if rembourse > 0 {
		doc.ligne(t.remboursements, dollars(rembourse, langue), false)
	}
	if d.JourTaux != nil {
		doc.pdf.Ln(2)
		doc.texte(t.taux + " " + jour(*d.JourTaux, t) + ".")
	}
	return doc.octets()
}

func nombreDeNuits(arrivee, depart string) int {
	a, err1 := time.Parse(time.DateOnly, arrivee)
	b, err2 := time.Parse(time.DateOnly, depart)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}
