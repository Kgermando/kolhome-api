// Package config lit la configuration dans les variables d'environnement.
package config

import (
	"errors"
	"net"
	"net/url"
	"strings"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/services/stockage"
)

type Config struct {
	Env          string
	Port         string
	DatabaseURL  string
	CORSOrigines []string
	// SiteURL est l'adresse publique du site, sans barre finale.
	SiteURL   string
	MediasDir string
	// LanguesIndexees : mêmes langues que « relue: true » dans kolhome-web.
	LanguesIndexees []models.Langue
	// Demo crée et montre des annonces d'exemple. Interdit en production.
	Demo bool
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
		CORSOrigines:    lireListe("CORS_ORIGINES"),
		SiteURL:         strings.TrimRight(lire("SITE_URL", "http://localhost:4000"), "/"),
		MediasDir:       lire("MEDIAS_DIR", "./medias"),
		Demo:            lire("DEMO", "false") == "true",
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

func construireDSN() (string, error) {
	motDePasse := lire("DB_PASSWORD", "")
	if motDePasse == "" {
		return "", errors.New("DATABASE_URL ou DB_PASSWORD doit être défini")
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(lire("DB_USER", "kolhome"), motDePasse),
		Host:     net.JoinHostPort(lire("DB_HOST", "localhost"), lire("DB_PORT", "5442")),
		Path:     lire("DB_NAME", "kolhome"),
		RawQuery: url.Values{"sslmode": {lire("DB_SSLMODE", "disable")}}.Encode(),
	}
	return u.String(), nil
}
