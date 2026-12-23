package utilisateur

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/kgermando/kolhome-api/models"
)

// Creer enregistre un compte, quel que soit son rôle.
func (r *Repository) Creer(ctx context.Context, role models.Role, nom, telephone, hash string, langue models.Langue) (models.Utilisateur, error) {
	var u models.Utilisateur
	err := r.db.QueryRow(ctx, `
INSERT INTO utilisateurs AS u (role, nom_complet, telephone, mot_de_passe_hash, langue)
VALUES ($1, $2, $3, $4, $5) RETURNING `+colonnes, string(role), nom, telephone, hash, string(langue)).Scan(champs(&u)...)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "utilisateurs_telephone_key" {
		return u, ErrTelephonePris
	}
	return u, err
}

func (r *Repository) AdminExiste(ctx context.Context) (bool, error) {
	var oui bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM utilisateurs WHERE role = 'admin' AND actif AND mot_de_passe_hash IS NOT NULL)`).Scan(&oui)
	return oui, err
}

func (r *Repository) Lister(ctx context.Context, role, recherche string) ([]models.Utilisateur, error) {
	lignes, err := r.db.Query(ctx, `SELECT `+colonnes+` FROM utilisateurs u
WHERE ($1 = '' OR u.role = $1) AND ($2 = '' OR strpos(lower(u.nom_complet || ' ' || u.telephone), lower($2)) > 0)
ORDER BY u.nom_complet LIMIT 100`, role, recherche)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.Utilisateur, error) {
		var u models.Utilisateur
		return u, l.Scan(champs(&u)...)
	})
}

// ParID renvoie nil si le compte n'existe pas.
func (r *Repository) ParID(ctx context.Context, id uuid.UUID) (*models.Utilisateur, error) {
	var u models.Utilisateur
	err := r.db.QueryRow(ctx, `SELECT `+colonnes+` FROM utilisateurs u WHERE u.id = $1`, id).Scan(champs(&u)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

// ChangerMotDePasse ferme toutes les sessions du compte, sauf celle donnée (nil : toutes).
func (r *Repository) ChangerMotDePasse(ctx context.Context, id uuid.UUID, hash string, garder []byte) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE utilisateurs SET mot_de_passe_hash = $2, modifie_le = now() WHERE id = $1`, id, hash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM sessions WHERE utilisateur_id = $1 AND ($2::bytea IS NULL OR jeton_hash <> $2)`, id, garder)
		return err
	})
}

// DevenirProprietaire ne change que les comptes client.
func (r *Repository) DevenirProprietaire(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE utilisateurs SET role = 'proprietaire', modifie_le = now() WHERE id = $1 AND role = 'client'`, id)
	return err
}
