package config

import (
	"log/slog"
	"net/url"
	"os"
	"strings"
)

// lireAdresses lit une liste d'adresses de sites séparées par des virgules et les ramène
// à leur origine (« https://kolhome-drc.com »). Une adresse sans « https:// » est complétée ;
// une adresse illisible est signalée dans le journal et ignorée, sans arrêter l'API.
func lireAdresses(cle string) []string {
	var adresses []string
	for _, brute := range strings.Split(os.Getenv(cle), ",") {
		texte := strings.TrimSpace(brute)
		if texte == "" {
			continue
		}
		if !strings.Contains(texte, "://") {
			texte = "https://" + texte
		}
		u, err := url.Parse(texte)
		if err != nil || u.Host == "" || strings.ContainsAny(u.Host, " \t") {
			slog.Warn("adresse ignorée, illisible", "variable", cle, "valeur", brute)
			continue
		}
		adresses = append(adresses, u.Scheme+"://"+u.Host)
	}
	return adresses
}
