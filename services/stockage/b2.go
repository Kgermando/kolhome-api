package stockage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// B2Config : clé d'application Backblaze limitée à un bucket privé. Endpoint comme
// « https://s3.eu-central-003.backblazeb2.com » (page du bucket, « Endpoint »).
type B2Config struct {
	Endpoint, Region, Bucket, CleID, Cle string
}

// B2 parle l'API S3 de Backblaze, en adressage « endpoint/bucket/clé ».
type B2 struct {
	base    *url.URL
	bucket  string
	signe   signataire
	client  *http.Client
	horloge func() time.Time
}

var regionB2 = regexp.MustCompile(`^s3\.([a-z0-9-]+)\.backblazeb2\.com$`)

func NewB2(c B2Config) (*B2, error) {
	if c.Endpoint == "" || c.CleID == "" || c.Cle == "" {
		return nil, errors.New("B2_ENDPOINT, B2_KEY_ID et B2_APPLICATION_KEY sont nécessaires avec B2_BUCKET")
	}
	if !strings.Contains(c.Endpoint, "://") {
		c.Endpoint = "https://" + c.Endpoint
	}
	base, err := url.Parse(strings.TrimRight(c.Endpoint, "/"))
	if err != nil || base.Host == "" {
		return nil, fmt.Errorf("B2_ENDPOINT incorrect : %q", c.Endpoint)
	}
	if c.Region == "" {
		m := regionB2.FindStringSubmatch(base.Hostname())
		if m == nil {
			return nil, errors.New("B2_REGION manquant : il ne se déduit pas de B2_ENDPOINT")
		}
		c.Region = m[1]
	}
	return &B2{
		base:    base,
		bucket:  c.Bucket,
		signe:   signataire{cle: c.CleID, secret: c.Cle, region: c.Region},
		client:  &http.Client{Timeout: 60 * time.Second},
		horloge: time.Now,
	}, nil
}

func (b *B2) Nom() string { return "Backblaze B2, bucket " + b.bucket }

func (b *B2) requete(ctx context.Context, methode, cle string, corps []byte) (*http.Request, error) {
	u := *b.base
	u.Path = "/" + b.bucket + "/" + cle
	var lecteur io.Reader
	if corps != nil {
		lecteur = bytes.NewReader(corps)
	}
	req, err := http.NewRequestWithContext(ctx, methode, u.String(), lecteur)
	if err != nil {
		return nil, err
	}
	return req, nil
}

func (b *B2) envoyer(req *http.Request, corps []byte) (*http.Response, error) {
	h := ContenuVide
	if corps != nil {
		h = empreinte(corps)
	}
	b.signe.signer(req, h, b.horloge())
	return b.client.Do(req)
}

func (b *B2) Ecrire(ctx context.Context, cle string, contenu []byte, typeContenu string) error {
	req, err := b.requete(ctx, http.MethodPut, cle, contenu)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", typeContenu)
	rep, err := b.envoyer(req, contenu)
	if err != nil {
		return err
	}
	defer rep.Body.Close()
	return erreurB2(rep, "envoi")
}

func (b *B2) Supprimer(ctx context.Context, cle string) error {
	req, err := b.requete(ctx, http.MethodDelete, cle, nil)
	if err != nil {
		return err
	}
	rep, err := b.envoyer(req, nil)
	if err != nil {
		return err
	}
	defer rep.Body.Close()
	if rep.StatusCode == http.StatusNotFound {
		return nil
	}
	return erreurB2(rep, "suppression")
}

func (b *B2) Lire(ctx context.Context, cle string) (Fichier, error) {
	req, err := b.requete(ctx, http.MethodGet, cle, nil)
	if err != nil {
		return Fichier{}, err
	}
	rep, err := b.envoyer(req, nil)
	if err != nil {
		return Fichier{}, err
	}
	if rep.StatusCode == http.StatusNotFound {
		rep.Body.Close()
		return Fichier{}, ErrIntrouvable
	}
	if err := erreurB2(rep, "lecture"); err != nil {
		rep.Body.Close()
		return Fichier{}, err
	}
	return Fichier{ReadCloser: rep.Body, Taille: rep.ContentLength, Type: rep.Header.Get("Content-Type")}, nil
}

// erreurB2 garde le début de la réponse XML de B2, qui donne la raison (clé refusée, bucket inconnu…).
func erreurB2(rep *http.Response, action string) error {
	if rep.StatusCode >= 200 && rep.StatusCode < 300 {
		return nil
	}
	detail, _ := io.ReadAll(io.LimitReader(rep.Body, 300))
	return fmt.Errorf("B2 %s : %s %s", action, rep.Status, strings.TrimSpace(string(detail)))
}
