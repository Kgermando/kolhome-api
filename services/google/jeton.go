package google

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Identite est ce que Google garantit sur la personne.
type Identite struct {
	Sub          string `json:"sub"`
	Email        string `json:"email"`
	EmailVerifie bool   `json:"email_verified"`
	Nom          string `json:"name"`
}

var ErrJeton = errors.New("jeton Google refusé")

type Verificateur struct {
	// ClientID est public : c'est l'identifiant OAuth du site, pas un secret.
	ClientID   string
	cles       *cles
	maintenant func() time.Time
}

func New(clientID string) *Verificateur {
	return &Verificateur{ClientID: clientID, cles: &cles{lire: telechargerCles}, maintenant: time.Now}
}

// Actif est faux tant que GOOGLE_CLIENT_ID n'est pas réglé.
func (v *Verificateur) Actif() bool { return v != nil && v.ClientID != "" }

// Verifier contrôle la signature, l'émetteur, le destinataire et la date du jeton.
func (v *Verificateur) Verifier(ctx context.Context, jeton string) (Identite, error) {
	parties := strings.Split(jeton, ".")
	if !v.Actif() || len(parties) != 3 || len(jeton) > 8<<10 {
		return Identite{}, ErrJeton
	}
	var entete struct{ Alg, Kid string }
	if err := decoder(parties[0], &entete); err != nil || entete.Alg != "RS256" {
		return Identite{}, ErrJeton
	}
	cle, err := v.cles.cle(ctx, entete.Kid)
	if err != nil {
		return Identite{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parties[2])
	empreinte := sha256.Sum256([]byte(parties[0] + "." + parties[1]))
	if err != nil || rsa.VerifyPKCS1v15(cle, crypto.SHA256, empreinte[:], signature) != nil {
		return Identite{}, ErrJeton
	}
	var contenu struct {
		Identite
		Iss string `json:"iss"`
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
	}
	if err := decoder(parties[1], &contenu); err != nil {
		return Identite{}, ErrJeton
	}
	maintenant := v.maintenant().Unix()
	if (contenu.Iss != "accounts.google.com" && contenu.Iss != "https://accounts.google.com") ||
		contenu.Aud != v.ClientID || contenu.Exp < maintenant || contenu.Sub == "" {
		return Identite{}, ErrJeton
	}
	return contenu.Identite, nil
}

func decoder(partie string, cible any) error {
	brut, err := base64.RawURLEncoding.DecodeString(partie)
	if err != nil {
		return err
	}
	return json.Unmarshal(brut, cible)
}
