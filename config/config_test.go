package config

import (
	"net/url"
	"testing"
)

func TestMotDePasseEncodeDansLeDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_PASSWORD", "p@ss/w:rd?")
	cfg, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if mdp, _ := u.User.Password(); mdp != "p@ss/w:rd?" {
		t.Fatalf("mot de passe altéré : %q", mdp)
	}
}

func TestDatabaseURLPrioritaire(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://a:b@c/d")
	t.Setenv("DB_PASSWORD", "x")
	cfg, err := Charger()
	if err != nil || cfg.DatabaseURL != "postgres://a:b@c/d" {
		t.Fatalf("DSN inattendu : %q, %v", cfg.DatabaseURL, err)
	}
}

func TestMotDePasseObligatoire(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_PASSWORD", "")
	if _, err := Charger(); err == nil {
		t.Fatal("une erreur était attendue")
	}
}

func TestDemoInterditeEnProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://a:b@c/d")
	t.Setenv("APP_ENV", "production")
	t.Setenv("DEMO", "true")
	if _, err := Charger(); err == nil {
		t.Fatal("une erreur était attendue")
	}
}
