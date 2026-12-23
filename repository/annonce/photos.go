package annonce

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Photo struct {
	Piece, Chemin    string
	Largeur, Hauteur int
}

func (t Tx) CompterPhotos(ctx context.Context, logement uuid.UUID) (int, error) {
	var n int
	err := t.tx.QueryRow(ctx, `SELECT count(*) FROM medias WHERE logement_id = $1 AND type = 'photo'`, logement).Scan(&n)
	return n, err
}

func (t Tx) AjouterPhoto(ctx context.Context, logement uuid.UUID, p Photo) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO medias (logement_id, type, piece, chemin, largeur, hauteur, position)
SELECT $1, 'photo', $2, $3, $4, $5, coalesce(max(position) + 1, 0) FROM medias WHERE logement_id = $1`,
		logement, p.Piece, p.Chemin, p.Largeur, p.Hauteur)
	return err
}

// RetirerPhoto renvoie le chemin des fichiers à effacer, ou une chaîne vide si la photo n'existe pas.
func (t Tx) RetirerPhoto(ctx context.Context, logement, photo uuid.UUID) (string, error) {
	var chemin string
	err := t.tx.QueryRow(ctx, `DELETE FROM medias WHERE id = $2 AND logement_id = $1 AND type = 'photo' RETURNING chemin`, logement, photo).Scan(&chemin)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return chemin, err
}

// MettreEnPremier choisit la photo montrée dans les listes.
func (t Tx) MettreEnPremier(ctx context.Context, logement, photo uuid.UUID) error {
	_, err := t.tx.Exec(ctx, `UPDATE medias SET position = (SELECT min(position) - 1 FROM medias WHERE logement_id = $1)
WHERE id = $2 AND logement_id = $1`, logement, photo)
	return err
}
