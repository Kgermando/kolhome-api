// Package config lit la configuration dans les variables d'environnement.
package config

import (
	"errors"
	"net"
	"net/url"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/services/stockage"
)

type Config struct {
	Env          string
	Port         string
	DatabaseURL  string
	CORSOrigines []string
	// SiteURL est l'adresse publique du site, sans barre finale. SITE_URL peut en donner
	// plusieurs, séparées par des virgules : la première est l'officielle, les autres
	// sont ajoutées aux origines acceptées.
	SiteURL   string
	MediasDir string
	// LanguesIndexees : mêmes langues que « relue: true » dans kolhome-web.
	LanguesIndexees []models.Langue
	// Demo crée et montre des annonces d'exemple. Interdit en production.
	Demo bool
	// TrustProxy : l'API est derrière le serveur du site (réseau privé de Railway) ;
	// l'IP du visiteur est lue dans X-Real-IP, posé par ce serveur. Sans domaine public pour l'API.
	TrustProxy bool
	// Premier compte de l'équipe, créé une seule fois.
	AdminNom, AdminTelephone, AdminMotDePasse string
	// GoogleClientID active « Se connecter avec Google ». Public, ce n'est pas un secret.
	GoogleClientID string
	// B2 : stockage des photos sur Backblaze. Sans B2_BUCKET, les photos restent dans MediasDir.
	B2 stockage.B2Config
}

func (c Config) Production() bool { return c.Env == "production" }

func Charger() (Config, error) {
	cfg := Config{
		Env:             lire("APP_ENV", "development"),
		Port:            lire("PORT", "8090"),
		DatabaseURL:     lire("DATABASE_URL", ""),
		CORSOrigines:    lireAdresses("CORS_ORIGINES"),
		SiteURL:         "http://localhost:4000",
		MediasDir:       lire("MEDIAS_DIR", "./medias"),
		Demo:            lire("DEMO", "false") == "true",
		TrustProxy:      lire("TRUST_PROXY", "false") == "true",
		AdminNom:        lire("ADMIN_NOM", "Équipe KolHome"),
		AdminTelephone:  lire("ADMIN_TELEPHONE", ""),
		AdminMotDePasse: lire("ADMIN_MOT_DE_PASSE", ""),
		GoogleClientID:  lire("GOOGLE_CLIENT_ID", ""),
		B2: stockage.B2Config{
			Endpoint: lire("B2_ENDPOINT", ""),
			Region:   lire("B2_REGION", ""),
			Bucket:   lire("B2_BUCKET", ""),
			CleID:    lire("B2_KEY_ID", ""),
			Cle:      lire("B2_APPLICATION_KEY", ""),
		},
	}
	if sites := lireAdresses("SITE_URL"); len(sites) > 0 {
		cfg.SiteURL = sites[0]
		cfg.CORSOrigines = append(cfg.CORSOrigines, sites[1:]...)
	}
	if cfg.Demo && cfg.Production() {
		return Config{}, errors.New("DEMO=true est interdit en production")
	}
	langues, err := lireLangues("LANGUES_INDEXEES")
	if err != nil {
		return Config{}, err
	}
	cfg.LanguesIndexees = langues
	if cfg.DatabaseURL == "" {
		dsn, err := construireDSN()
		if err != nil {
			return Config{}, err
		}
		cfg.DatabaseURL = dsn
	}
	return cfg, nil
}

// construireDSN assemble la connexion à partir de DB_* ; les noms de Railway
// (PGHOST, PGPORT, PGUSER, PGPASSWORD, PGDATABASE, PGSSLMODE) sont acceptés aussi.
// Le mot de passe est encodé : aucun échappement à faire à la main.
func construireDSN() (string, error) {
	motDePasse := lirePremiere("", "DB_PASSWORD", "PGPASSWORD")
	if motDePasse == "" {
		return "", errors.New("DATABASE_URL, DB_PASSWORD ou PGPASSWORD doit être défini")
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(lirePremiere("kolhome", "DB_USER", "PGUSER"), motDePasse),
		Host:     net.JoinHostPort(lirePremiere("localhost", "DB_HOST", "PGHOST"), lirePremiere("5442", "DB_PORT", "PGPORT")),
		Path:     lirePremiere("kolhome", "DB_NAME", "PGDATABASE"),
		RawQuery: url.Values{"sslmode": {lirePremiere("disable", "DB_SSLMODE", "PGSSLMODE")}}.Encode(),
	}
	return u.String(), nil
}
