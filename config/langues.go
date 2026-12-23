package config

import (
	"fmt"

	"github.com/kgermando/kolhome-api/models"
)

// lireLangues lit une liste de langues (français seul par défaut).
func lireLangues(cle string) ([]models.Langue, error) {
	codes := lireListe(cle)
	if len(codes) == 0 {
		return []models.Langue{models.Francais}, nil
	}
	langues := make([]models.Langue, len(codes))
	for i, code := range codes {
		langues[i] = models.Langue(code)
		if !langues[i].Valide() {
			return nil, fmt.Errorf("%s : langue inconnue %q", cle, code)
		}
	}
	return langues, nil
}
