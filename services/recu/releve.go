package recu

import (
	"fmt"
	"time"

	"github.com/kgermando/kolhome-api/models"
)

// Releve : détail d'un versement fait à un propriétaire, en français comme son espace.
func Releve(r models.Releve, maintenant time.Time) ([]byte, error) {
	t := textesDe(models.Francais)
	fr := models.Francais
	doc := nouveau("Relevé de versement", "KolHome, Kolwezi. Relevé établi à partir des versements enregistrés par l'équipe KolHome.")

	doc.ligne("Propriétaire", r.Proprietaire.Nom+" · "+r.Proprietaire.Telephone, false)
	doc.ligne("Versé le", date(r.Le, t), false)
	doc.ligne("Moyen", operateur(r.Operateur)+" · référence "+r.Reference, false)
	doc.ligne("Montant versé", dollars(r.MontantCents, fr), true)
	doc.ligne("Émis le", date(maintenant, t), false)

	doc.section(fmt.Sprintf("Séjours payés (%d)", len(r.Sejours)))
	var lignes [][]string
	annulation := false
	for _, s := range r.Sejours {
		sejour := jour(s.Arrivee, t) + " – " + jour(s.Depart, t)
		if s.Statut == models.Annulee {
			sejour += " (annulé)"
			annulation = true
		}
		lignes = append(lignes, []string{s.Reference, s.Logement, sejour, dollars(s.CommissionCents, fr), dollars(s.PartCents, fr)})
	}
	doc.tableau([]string{"Référence", "Logement", "Séjour", "Commission", "Votre part"},
		[]float64{26, 46, 52, 25, largeur - 149}, []bool{false, false, false, true, true}, lignes)
	if annulation {
		doc.pdf.Ln(3)
		doc.texte("Séjour annulé : votre part est calculée sur ce que le client a payé et qui ne lui a pas été remboursé.")
	}
	return doc.octets()
}
