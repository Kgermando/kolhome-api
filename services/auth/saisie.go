package auth

import (
	"strings"
	"unicode/utf8"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

const (
	motDePasseMin = 8
	motDePasseMax = 128
	nomMax        = 100
)

// identite nettoie le nom et le numéro de téléphone.
func identite(nom, telephone string) (string, string, error) {
	nom = strings.Join(strings.Fields(nom), " ")
	if n := utf8.RuneCountInString(nom); n < 2 || n > nomMax {
		return "", "", models.Invalide("nom_invalide", "Indiquez le nom complet.")
	}
	numero, ok := utils.Telephone(telephone)
	if !ok {
		return "", "", models.Invalide("telephone_invalide", "Ce numéro de téléphone est incorrect.")
	}
	return nom, numero, nil
}

func motDePasseValide(motDePasse string) error {
	if n := utf8.RuneCountInString(motDePasse); n < motDePasseMin || n > motDePasseMax {
		return models.Invalide("mot_de_passe_court", "Le mot de passe doit avoir au moins 8 caractères.")
	}
	return nil
}
