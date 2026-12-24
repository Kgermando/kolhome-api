package config

import (
	"os"
	"strings"
)

func lire(cle, defaut string) string {
	if v := strings.TrimSpace(os.Getenv(cle)); v != "" {
		return v
	}
	return defaut
}

func lireListe(cle string) []string {
	var valeurs []string
	for _, v := range strings.Split(os.Getenv(cle), ",") {
		if v = strings.TrimSpace(v); v != "" {
			valeurs = append(valeurs, v)
		}
	}
	return valeurs
}

// lirePremiere renvoie la première variable non vide parmi cles, sinon defaut.
// Sert aux noms de Railway (PGHOST…) acceptés en plus des noms DB_*.
func lirePremiere(defaut string, cles ...string) string {
	for _, cle := range cles {
		if v := strings.TrimSpace(os.Getenv(cle)); v != "" {
			return v
		}
	}
	return defaut
}
