package annonce

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kgermando/kolhome-api/models"
)

const (
	nomMin, nomMax = 3, 80
	descriptionMax = 2000
	chambresMax    = 20
	capaciteMax    = 40
	// De 5 $ à 2 000 $ la nuit : au-delà, c'est presque toujours une erreur de saisie.
	prixMin, prixMax = 5_00, 2000_00
)

var equipementsConnus = []string{"wifi", "groupe-electrogene", "climatisation", "parking", "gardien", "eau-chaude", "cuisine-equipee", "television"}

func nettoyer(s models.SaisieAnnonce) (models.SaisieAnnonce, error) {
	s.Nom = strings.Join(strings.Fields(s.Nom), " ")
	s.Description = strings.TrimSpace(s.Description)
	nom := utf8.RuneCountInString(s.Nom)
	switch {
	case s.Type != "appartement" && s.Type != "maison":
		return s, models.Invalide("type_invalide", "Choisissez appartement ou maison.")
	case nom < nomMin || nom > nomMax:
		return s, models.Invalide("nom_annonce_invalide", "Le nom doit avoir entre 3 et 80 caractères.")
	case utf8.RuneCountInString(s.Description) > descriptionMax:
		return s, models.Invalide("description_longue", "La description dépasse 2 000 caractères.")
	case s.Chambres < 0 || s.Chambres > chambresMax:
		return s, models.Invalide("chambres_invalides", "Le nombre de chambres est incorrect.")
	case s.Capacite < 1 || s.Capacite > capaciteMax:
		return s, models.Invalide("capacite_invalide", "Le nombre de personnes est incorrect.")
	}
	for _, e := range s.Equipements {
		if !slices.Contains(equipementsConnus, e) {
			return s, models.Invalide("equipement_inconnu", "Un équipement choisi n'existe pas.")
		}
	}
	return s, verifierPrix(s.PrixNuitCents)
}

func verifierPrix(cents int64) error {
	if cents < prixMin || cents > prixMax {
		return models.Invalide("prix_invalide", "Le prix d'une nuit doit être entre 5 $ et 2 000 $.")
	}
	return nil
}

// adresse donne « appartement-2-chambres-golf » ou « studio-centre-ville ».
func adresse(s models.SaisieAnnonce) string {
	switch {
	case s.Chambres == 0 && s.Type == "appartement":
		return "studio-" + s.Quartier
	case s.Chambres == 0:
		return s.Type + "-" + s.Quartier
	case s.Chambres == 1:
		return fmt.Sprintf("%s-1-chambre-%s", s.Type, s.Quartier)
	}
	return fmt.Sprintf("%s-%d-chambres-%s", s.Type, s.Chambres, s.Quartier)
}

// memeAdresse reconnaît aussi « appartement-2-chambres-golf-3 ».
func memeAdresse(slug, base string) bool {
	numero, ok := strings.CutPrefix(slug, base)
	return ok && strings.Trim(numero, "-0123456789") == ""
}
