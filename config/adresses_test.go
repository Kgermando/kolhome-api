package config

import (
	"slices"
	"testing"
)

func TestLireAdresses(t *testing.T) {
	t.Setenv("ESSAI", " https://kolhome-drc.com/, https://kolhome-web-production.up.railway.app ,www.kolhome-drc.com,https://exemple .com,")
	attendu := []string{"https://kolhome-drc.com", "https://kolhome-web-production.up.railway.app", "https://www.kolhome-drc.com"}
	if obtenu := lireAdresses("ESSAI"); !slices.Equal(obtenu, attendu) {
		t.Fatalf("obtenu %v, attendu %v", obtenu, attendu)
	}
}

func TestSiteURLMultiple(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://essai")
	t.Setenv("SITE_URL", "https://kolhome-drc.com, https://kolhome-web-production.up.railway.app")
	t.Setenv("CORS_ORIGINES", "")
	cfg, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://kolhome-drc.com" {
		t.Errorf("SiteURL = %q", cfg.SiteURL)
	}
	if !slices.Equal(cfg.CORSOrigines, []string{"https://kolhome-web-production.up.railway.app"}) {
		t.Errorf("CORSOrigines = %v", cfg.CORSOrigines)
	}
}

func TestNomsRailway(t *testing.T) {
	for _, cle := range []string{"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE"} {
		t.Setenv(cle, "")
	}
	t.Setenv("PGHOST", "postgres.railway.internal")
	t.Setenv("PGPORT", "5432")
	t.Setenv("PGUSER", "postgres")
	t.Setenv("PGPASSWORD", "m/d p@ss")
	t.Setenv("PGDATABASE", "railway")
	t.Setenv("TRUST_PROXY", "true")
	cfg, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	if attendu := "postgres://postgres:m%2Fd%20p%40ss@postgres.railway.internal:5432/railway?sslmode=disable"; cfg.DatabaseURL != attendu {
		t.Errorf("DatabaseURL = %q, attendu %q", cfg.DatabaseURL, attendu)
	}
	if !cfg.TrustProxy {
		t.Error("TRUST_PROXY=true non pris en compte")
	}
}
