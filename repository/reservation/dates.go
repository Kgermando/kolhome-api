package reservation

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// Les blocages dépassés sont annulés et leurs dates libérées. $1 : un logement, ou NULL pour tous.
const expirer = `
WITH expirees AS (
    UPDATE reservations SET statut = 'expiree', modifie_le = now()
    WHERE statut = 'attente_acompte' AND expire_le <= now() AND ($1::uuid IS NULL OR logement_id = $1)
    RETURNING id
), liberees AS (
    DELETE FROM occupations USING expirees WHERE reservation_id = expirees.id
)
INSERT INTO reservation_evenements (reservation_id, type) SELECT id, 'expiree' FROM expirees`

func (r *Repository) Expirer(ctx context.Context) (int64, error) {
	res, err := r.db.Exec(ctx, expirer, nil)
	return res.RowsAffected(), err
}

func (t Tx) ExpirerLogement(ctx context.Context, logement uuid.UUID) error {
	_, err := t.tx.Exec(ctx, expirer, logement)
	return err
}

// Occuper échoue avec ErrDatesPrises si une seule nuit est déjà prise.
func (t Tx) Occuper(ctx context.Context, logement, reservation uuid.UUID, p models.Periode) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO occupations (logement_id, reservation_id, periode)
VALUES ($1, $2, daterange($3::date, $4::date))`, logement, reservation, p.Debut, p.Fin)
	return traduire(err)
}

// OccuperSiLibre garde la transaction utilisable si les dates sont prises.
func (t Tx) OccuperSiLibre(ctx context.Context, logement, reservation uuid.UUID, p models.Periode) error {
	return pgx.BeginFunc(ctx, t.tx, func(tx pgx.Tx) error { return Tx{tx}.Occuper(ctx, logement, reservation, p) })
}

func (t Tx) Liberer(ctx context.Context, reservation uuid.UUID) error {
	_, err := t.tx.Exec(ctx, `DELETE FROM occupations WHERE reservation_id = $1`, reservation)
	return err
}

// DatesPrises ignore les blocages dépassés, même si la tâche de nettoyage n'est pas encore passée.
func (r *Repository) DatesPrises(ctx context.Context, logement uuid.UUID, p models.Periode) ([]models.Periode, error) {
	lignes, err := r.db.Query(ctx, `
SELECT lower(o.periode)::text, upper(o.periode)::text FROM occupations o
LEFT JOIN reservations r ON r.id = o.reservation_id
WHERE o.logement_id = $1 AND o.periode && daterange($2::date, $3::date)
  AND (r.id IS NULL OR r.statut <> 'attente_acompte' OR r.expire_le > now())
ORDER BY 1`, logement, p.Debut, p.Fin)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Periode])
}
