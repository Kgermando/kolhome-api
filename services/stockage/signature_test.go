package stockage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Exemple « GET Object » de la documentation AWS (sig-v4-header-based-auth.html).
func TestSignatureExempleAWS(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	s := signataire{cle: "AKIAIOSFODNN7EXAMPLE", secret: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", region: "us-east-1"}
	s.signer(req, ContenuVide, time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC))
	attendu := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
		"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got := req.Header.Get("Authorization"); got != attendu {
		t.Fatalf("signature :\n%s\nattendu :\n%s", got, attendu)
	}
}

func TestRegionDeduite(t *testing.T) {
	b, err := NewB2(B2Config{Endpoint: "s3.eu-central-003.backblazeb2.com", Bucket: "kolhome", CleID: "id", Cle: "secret"})
	if err != nil || b.signe.region != "eu-central-003" || b.base.String() != "https://s3.eu-central-003.backblazeb2.com" {
		t.Fatalf("%+v %v", b, err)
	}
	if _, err := NewB2(B2Config{Endpoint: "https://exemple.com", Bucket: "kolhome", CleID: "id", Cle: "secret"}); err == nil {
		t.Fatal("région introuvable acceptée")
	}
	if _, err := NewB2(B2Config{Bucket: "kolhome"}); err == nil {
		t.Fatal("clés manquantes acceptées")
	}
}

// Faux serveur S3 : vérifie le chemin, la signature présente et les codes de réponse.
func TestB2EcrireLireSupprimer(t *testing.T) {
	objets := map[string][]byte{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=id/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodPut:
			corps, _ := io.ReadAll(r.Body)
			if r.Header.Get("x-amz-content-sha256") != empreinte(corps) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			objets[r.URL.Path] = corps
		case http.MethodGet:
			corps, ok := objets[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "image/webp")
			w.Write(corps)
		case http.MethodDelete:
			delete(objets, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	b, err := NewB2(B2Config{Endpoint: srv.URL, Region: "eu-central-003", Bucket: "kolhome", CleID: "id", Cle: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := b.Ecrire(ctx, "ab/photo-640.webp", []byte("image"), "image/webp"); err != nil {
		t.Fatal(err)
	}
	if _, ok := objets["/kolhome/ab/photo-640.webp"]; !ok {
		t.Fatalf("clé envoyée : %v", objets)
	}
	f, err := b.Lire(ctx, "ab/photo-640.webp")
	if err != nil {
		t.Fatal(err)
	}
	contenu, _ := io.ReadAll(f)
	f.Close()
	if !bytes.Equal(contenu, []byte("image")) || f.Type != "image/webp" {
		t.Fatalf("%q %q", contenu, f.Type)
	}
	if err := b.Supprimer(ctx, "ab/photo-640.webp"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Lire(ctx, "ab/photo-640.webp"); err != ErrIntrouvable {
		t.Fatalf("après suppression : %v", err)
	}
}

func TestDisque(t *testing.T) {
	d := NewDisque(t.TempDir())
	ctx := context.Background()
	if err := d.Ecrire(ctx, "ab/x-320.webp", []byte("abc"), "image/webp"); err != nil {
		t.Fatal(err)
	}
	f, err := d.Lire(ctx, "ab/x-320.webp")
	if err != nil || f.Taille != 3 || f.Type != "image/webp" {
		t.Fatalf("%+v %v", f, err)
	}
	f.Close()
	if err := d.Supprimer(ctx, "ab/x-320.webp"); err != nil {
		t.Fatal(err)
	}
	if err := d.Supprimer(ctx, "ab/x-320.webp"); err != nil {
		t.Fatal("supprimer deux fois doit réussir")
	}
	if _, err := d.Lire(ctx, "ab/x-320.webp"); err != ErrIntrouvable {
		t.Fatal(err)
	}
}
