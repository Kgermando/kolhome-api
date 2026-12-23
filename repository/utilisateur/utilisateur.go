// Package utilisateur lit et écrit les comptes et leurs sessions.
package utilisateur

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
)

var ErrTelephonePris = errors.New("téléphone déjà utilisé")

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const colonnes = `u.id, u.role, u.nom_complet, u.telephone, u.langue`

func champs(u *models.Utilisateur) []any {
	return []any{&u.ID, &u.Role, &u.Nom, &u.Telephone, &u.Langue}
}

// ParTelephone renvoie aussi l'empreinte du mot de passe ; nil si le compte n'existe pas ou est désactivé.
func (r *Repository) ParTelephone(ctx context.Context, telephone string) (*models.Utilisateur, string, error) {
	var (
		u    models.Utilisateur
		hash string
	)
	err := r.db.QueryRow(ctx, `SELECT `+colonnes+`, mot_de_passe_hash FROM utilisateurs u
WHERE u.telephone = $1 AND u.actif AND u.mot_de_passe_hash IS NOT NULL`, telephone).Scan(append(champs(&u), &hash)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	return &u, hash, err
}
