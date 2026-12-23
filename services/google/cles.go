// Package google vérifie les jetons de « Se connecter avec Google », sans clé secrète.
package google

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const adresseCles = "https://www.googleapis.com/oauth2/v3/certs"

// cles garde en mémoire les clés publiques de Google, qui changent quelques fois par mois.
type cles struct {
	mu     sync.Mutex
	parID  map[string]*rsa.PublicKey
	luesLe time.Time
	lire   func(context.Context) (map[string]*rsa.PublicKey, error)
}

const dureeCles = time.Hour

// cle relit la liste si elle est ancienne, ou si Google utilise une clé inconnue.
func (c *cles) cle(ctx context.Context, id string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if k, ok := c.parID[id]; ok && time.Since(c.luesLe) < dureeCles {
		return k, nil
	}
	nouvelles, err := c.lire(ctx)
	if err != nil {
		return nil, err
	}
	c.parID, c.luesLe = nouvelles, time.Now()
	if k, ok := c.parID[id]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("clé Google inconnue : %s", id)
}

var clientHTTP = &http.Client{Timeout: 10 * time.Second}

func telechargerCles(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresseCles, nil)
	if err != nil {
		return nil, err
	}
	rep, err := clientHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("clés Google : réponse %d", rep.StatusCode)
	}
	var corps struct {
		Keys []struct{ Kid, Kty, N, E string }
	}
	if err := json.NewDecoder(rep.Body).Decode(&corps); err != nil {
		return nil, err
	}
	resultat := map[string]*rsa.PublicKey{}
	for _, k := range corps.Keys {
		if k.Kty != "RSA" {
			continue
		}
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if err1 != nil || err2 != nil {
			continue
		}
		resultat[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	return resultat, nil
}
