package google

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func signer(t *testing.T, cle *rsa.PrivateKey, kid string, contenu map[string]any) string {
	t.Helper()
	b64 := func(v any) string {
		brut, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(brut)
	}
	debut := b64(map[string]string{"alg": "RS256", "kid": kid}) + "." + b64(contenu)
	empreinte := sha256.Sum256([]byte(debut))
	sig, err := rsa.SignPKCS1v15(rand.Reader, cle, crypto.SHA256, empreinte[:])
	if err != nil {
		t.Fatal(err)
	}
	return debut + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestVerifier(t *testing.T) {
	cle, _ := rsa.GenerateKey(rand.Reader, 2048)
	autre, _ := rsa.GenerateKey(rand.Reader, 2048)
	v := New("site.apps.googleusercontent.com")
	v.cles.lire = func(context.Context) (map[string]*rsa.PublicKey, error) {
		return map[string]*rsa.PublicKey{"k1": &cle.PublicKey}, nil
	}
	bon := func() map[string]any {
		return map[string]any{"iss": "https://accounts.google.com", "aud": v.ClientID, "sub": "123", "name": "Awa",
			"exp": time.Now().Add(time.Hour).Unix()}
	}
	id, err := v.Verifier(t.Context(), signer(t, cle, "k1", bon()))
	if err != nil || id.Sub != "123" || id.Nom != "Awa" {
		t.Fatalf("%+v, %v", id, err)
	}
	for nom, jeton := range map[string]string{
		"autre site":    signer(t, cle, "k1", func() map[string]any { c := bon(); c["aud"] = "autre"; return c }()),
		"expiré":        signer(t, cle, "k1", func() map[string]any { c := bon(); c["exp"] = 1; return c }()),
		"faux émetteur": signer(t, cle, "k1", func() map[string]any { c := bon(); c["iss"] = "mal.test"; return c }()),
		"fausse clé":    signer(t, autre, "k1", bon()),
		"illisible":     "a.b.c",
	} {
		if _, err := v.Verifier(t.Context(), jeton); err == nil {
			t.Errorf("%s accepté", nom)
		}
	}
	if _, err := New("").Verifier(t.Context(), signer(t, cle, "k1", bon())); err == nil {
		t.Error("accepté sans GOOGLE_CLIENT_ID")
	}
}
