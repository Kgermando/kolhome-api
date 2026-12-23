package utilisateur

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (r *Repository) OuvrirSession(ctx context.Context, utilisateur uuid.UUID, empreinte []byte, expireLe time.Time) error {
	_, err := r.db.Exec(ctx, `INSERT INTO sessions (utilisateur_id, jeton_hash, expire_le) VALUES ($1, $2, $3)`,
		utilisateur, empreinte, expireLe)
	return err
}

// ParSession renvoie nil si la session est inconnue ou terminée.
func (r *Repository) ParSession(ctx context.Context, empreinte []byte) (*models.Utilisateur, error) {
	var u models.Utilisateur
	err := r.db.QueryRow(ctx, `SELECT `+colonnes+` FROM sessions s JOIN utilisateurs u ON u.id = s.utilisateur_id
WHERE s.jeton_hash = $1 AND s.expire_le > now() AND u.actif`, empreinte).Scan(champs(&u)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (r *Repository) FermerSession(ctx context.Context, empreinte []byte) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE jeton_hash = $1`, empreinte)
	return err
}

func (r *Repository) NettoyerSessions(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE expire_le <= now()`)
	return err
}
