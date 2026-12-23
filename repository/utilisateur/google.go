package utilisateur

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/kgermando/kolhome-api/models"
)

// ParGoogle renvoie nil si aucun compte actif n'est lié à ce compte Google.
func (r *Repository) ParGoogle(ctx context.Context, sub string) (*models.Utilisateur, error) {
	var u models.Utilisateur
	err := r.db.QueryRow(ctx, `SELECT `+colonnes+` FROM utilisateurs u WHERE u.google_sub = $1 AND u.actif`, sub).Scan(champs(&u)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

// CreerGoogle crée un compte client sans mot de passe.
func (r *Repository) CreerGoogle(ctx context.Context, sub, email, nom, telephone string, langue models.Langue) (models.Utilisateur, error) {
	var u models.Utilisateur
	err := r.db.QueryRow(ctx, `
INSERT INTO utilisateurs AS u (role, nom_complet, telephone, email, google_sub, langue)
VALUES ('client', $1, $2, nullif($3, ''), $4, $5) RETURNING `+colonnes, nom, telephone, email, sub, string(langue)).Scan(champs(&u)...)
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.ConstraintName {
		case "utilisateurs_telephone_key":
			return u, ErrTelephonePris
		case "utilisateurs_email_unique":
			// Adresse déjà connue sur un autre compte : on crée le compte sans elle.
			return r.CreerGoogle(ctx, sub, "", nom, telephone, langue)
		}
	}
	return u, err
}
