package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

type FiltreEquipe struct {
	// Statut : un statut de réservation, « retard » pour un solde en retard, ou vide pour tout.
	Statut    string
	Recherche string
	Limite    int
	Decalage  int
}

const pourEquipe = `SELECT ` + colonnes + `,
    c.id, c.nom_complet, c.telephone, p.id, p.nom_complet, p.telephone,
    ` + Commission + `, ` + Part + `, r.reversement_id IS NOT NULL` + jointures + `
JOIN utilisateurs c ON c.id = r.client_id
JOIN utilisateurs p ON p.id = l.proprietaire_id`

// EnRetard : solde attendu avant aujourd'hui, et aucune référence donnée. Aussi compté par le tableau de bord.
const EnRetard = `(r.statut = 'confirmee' AND r.acompte_cents < r.total_cents
    AND r.solde_avant < (now() AT TIME ZONE 'Africa/Lubumbashi')::date
    AND NOT EXISTS (SELECT 1 FROM paiements s WHERE s.reservation_id = r.id AND s.type = 'solde' AND s.statut <> 'rejete'))`

func lireEquipe(ligne pgx.CollectableRow) (models.ReservationEquipe, error) {
	var r models.ReservationEquipe
	err := ligne.Scan(append(champs(&r.Reservation),
		&r.Client.ID, &r.Client.Nom, &r.Client.Telephone, &r.Proprietaire.ID, &r.Proprietaire.Nom, &r.Proprietaire.Telephone,
		&r.CommissionCents, &r.PartProprietaireCents, &r.Reversee)...)
	return r, err
}

func (r *Repository) PourEquipe(ctx context.Context, f FiltreEquipe) ([]models.ReservationEquipe, error) {
	lignes, err := r.db.Query(ctx, pourEquipe+`
WHERE ($2 = '' OR ($2 = 'retard' AND `+EnRetard+`)
    OR r.statut = $2 AND NOT (r.statut = 'attente_acompte' AND r.expire_le <= now()))
  AND ($3 = '' OR strpos(lower(concat_ws(' ', r.reference, c.nom_complet, c.telephone, fr.nom)), lower($3)) > 0)
ORDER BY r.cree_le DESC LIMIT $4 OFFSET $5`, string(models.Francais), f.Statut, f.Recherche, f.Limite, f.Decalage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, lireEquipe)
}

// UnePourEquipe renvoie nil si la réservation n'existe pas.
func (r *Repository) UnePourEquipe(ctx context.Context, id uuid.UUID) (*models.ReservationEquipe, []models.Paiement, error) {
	lignes, err := r.db.Query(ctx, pourEquipe+` WHERE r.id = $2`, string(models.Francais), id)
	if err != nil {
		return nil, nil, err
	}
	res, err := pgx.CollectExactlyOneRow(lignes, lireEquipe)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	paiements, err := paiementsDe(ctx, r.db, id)
	return &res, paiements, err
}

// Client renvoie le client d'une réservation, ou un UUID nul.
func (t Tx) Client(ctx context.Context, reservation uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := t.tx.QueryRow(ctx, `SELECT client_id FROM reservations WHERE id = $1`, reservation).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

// Reversee indique si l'argent est déjà parti chez le propriétaire.
func (t Tx) Reversee(ctx context.Context, reservation uuid.UUID) (bool, error) {
	var oui bool
	err := t.tx.QueryRow(ctx, `SELECT reversement_id IS NOT NULL FROM reservations WHERE id = $1`, reservation).Scan(&oui)
	return oui, err
}
