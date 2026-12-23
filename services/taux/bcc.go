package taux

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kgermando/kolhome-api/models"
)

const (
	adresseBCC = "https://www.bcc.cd/marche-des-changes/cours-de-change"
	pageMax    = 10 << 20
)

var clientHTTP = &http.Client{Timeout: 30 * time.Second}

// telecharger lit le taux du jour sur le site de la BCC, qui n'a pas d'API officielle.
func telecharger(ctx context.Context) (models.Taux, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresseBCC, nil)
	if err != nil {
		return models.Taux{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible)")
	rep, err := clientHTTP.Do(req)
	if err != nil {
		return models.Taux{}, err
	}
	defer rep.Body.Close()
	if rep.StatusCode != http.StatusOK {
		return models.Taux{}, fmt.Errorf("bcc.cd a répondu %d", rep.StatusCode)
	}
	return extraire(io.LimitReader(rep.Body, pageMax))
}

var errPageChangee = errors.New("taux USD introuvable : la page de la BCC a peut-être changé")
