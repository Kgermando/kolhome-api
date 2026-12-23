// Package reversement enregistre l'argent versé aux propriétaires.
package reversement

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/repository/reservation"
)

var (
	ErrReferencePrise = errors.New("référence de versement déjà utilisée")
	ErrMontantChange  = errors.New("le montant à verser a changé")
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Du : la date d'arrivée est passée et le propriétaire n'a pas encore reçu sa part. Séjour : le client a
// tout payé. Annulation par le client : KolHome a gardé une partie de ce qu'il a payé.
const Du = `(r.reversement_id IS NULL AND r.arrivee <= (now() AT TIME ZONE 'Africa/Lubumbashi')::date
    AND ((r.statut = 'confirmee'
          AND r.total_cents <= (SELECT coalesce(sum(montant_cents), 0) FROM paiements WHERE reservation_id = r.id AND statut = 'confirme'))
      OR (r.statut = 'annulee' AND ` + reservation.Garde + ` > 0)))`

func (r *Repository) AFaire(ctx context.Context) ([]models.AReverser, error) {
	lignes, err := r.db.Query(ctx, `
SELECT u.id, u.nom_complet, u.telephone, count(*), sum(`+reservation.Part+`)::bigint
FROM reservations r JOIN logements l ON l.id = r.logement_id JOIN utilisateurs u ON u.id = l.proprietaire_id
WHERE `+Du+` GROUP BY u.id ORDER BY min(r.arrivee)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.AReverser, error) {
		var a models.AReverser
		err := l.Scan(&a.Proprietaire.ID, &a.Proprietaire.Nom, &a.Proprietaire.Telephone, &a.Reservations, &a.MontantCents)
		return a, err
	})
}

// Lister : proprietaire vaut nil pour l'équipe.
func (r *Repository) Lister(ctx context.Context, proprietaire *uuid.UUID) ([]models.Reversement, error) {
	lignes, err := r.db.Query(ctx, `
SELECT v.id, u.nom_complet, v.montant_cents, o.nom, v.reference, (SELECT count(*) FROM reservations WHERE reversement_id = v.id), v.cree_le
FROM reversements v JOIN utilisateurs u ON u.id = v.proprietaire_id JOIN operateurs_paiement o ON o.code = v.operateur
WHERE $1::uuid IS NULL OR v.proprietaire_id = $1 ORDER BY v.cree_le DESC LIMIT 100`, proprietaire)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Reversement])
}

type Nouveau struct {
	Proprietaire, Auteur uuid.UUID
	// AttenduCents est le montant vu et envoyé par l'équipe.
	AttenduCents         int64
	Operateur, Reference string
}

// Creer marque toutes les réservations dues de ce propriétaire. Deux personnes ne peuvent pas payer deux fois.
func (r *Repository) Creer(ctx context.Context, n Nouveau) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		lignes, err := tx.Query(ctx, `SELECT r.id, `+reservation.Part+` FROM reservations r JOIN logements l ON l.id = r.logement_id
WHERE l.proprietaire_id = $1 AND `+Du+` FOR UPDATE OF r`, n.Proprietaire)
		if err != nil {
			return err
		}
		var (
			ids         []uuid.UUID
			id          uuid.UUID
			part, somme int64
		)
		if _, err := pgx.ForEachRow(lignes, []any{&id, &part}, func() error {
			ids, somme = append(ids, id), somme+part
			return nil
		}); err != nil {
			return err
		}
		if somme == 0 || somme != n.AttenduCents {
			return ErrMontantChange
		}
		var versement uuid.UUID
		err = tx.QueryRow(ctx, `INSERT INTO reversements (proprietaire_id, montant_cents, operateur, reference, fait_par)
VALUES ($1, $2, $3, $4, $5) RETURNING id`, n.Proprietaire, somme, n.Operateur, n.Reference, n.Auteur).Scan(&versement)
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.ConstraintName == "reversement_reference_unique" {
			return ErrReferencePrise
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE reservations SET reversement_id = $1, modifie_le = now() WHERE id = ANY($2)`, versement, ids)
		return err
	})
}
