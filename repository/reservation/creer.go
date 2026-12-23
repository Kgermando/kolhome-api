package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Offre est ce qu'il faut savoir d'un logement pour le réserver.
type Offre struct {
	ID            uuid.UUID
	Capacite      int
	PrixNuitCents int64
	CommissionBps int
}

const offre = `SELECT id, capacite, prix_nuit_cents, commission_bps FROM logements
WHERE slug = $1 AND statut = 'publie' AND commission_bps IS NOT NULL AND (NOT exemple OR $2)`

// Offre renvoie nil si le logement n'est pas réservable.
func (r *Repository) Offre(ctx context.Context, slug string, avecExemples bool) (*Offre, error) {
	return lireOffre(r.db.QueryRow(ctx, offre, slug, avecExemples))
}

// Offre verrouille le logement : son prix ne peut pas changer pendant la réservation.
func (t Tx) Offre(ctx context.Context, slug string, avecExemples bool) (*Offre, error) {
	return lireOffre(t.tx.QueryRow(ctx, offre+` FOR SHARE`, slug, avecExemples))
}

func lireOffre(ligne pgx.Row) (*Offre, error) {
	var o Offre
	err := ligne.Scan(&o.ID, &o.Capacite, &o.PrixNuitCents, &o.CommissionBps)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &o, err
}

// EnAttente compte les réservations non payées du client, et le verrouille pour qu'il n'en crée pas deux à la fois.
func (t Tx) EnAttente(ctx context.Context, client uuid.UUID) (int, error) {
	if _, err := t.tx.Exec(ctx, `SELECT 1 FROM utilisateurs WHERE id = $1 FOR UPDATE`, client); err != nil {
		return 0, err
	}
	var n int
	err := t.tx.QueryRow(ctx, `SELECT count(*) FROM reservations
WHERE client_id = $1 AND statut = 'attente_acompte' AND expire_le > now()`, client).Scan(&n)
	return n, err
}

type Nouvelle struct {
	Reference                                string
	Logement, Client                         uuid.UUID
	Arrivee, Depart, SoldeAvant              string
	Personnes, CommissionBps, BlocageMinutes int
	PrixNuitCents, TotalCents, AcompteCents  int64
	CommissionCents, PartProprietaireCents   int64
	Taux                                     *uuid.UUID
	TotalCDF, AcompteCDF                     *int64
}

func (t Tx) Creer(ctx context.Context, n Nouvelle) (uuid.UUID, error) {
	var id uuid.UUID
	err := t.tx.QueryRow(ctx, `
INSERT INTO reservations (reference, logement_id, client_id, arrivee, depart, personnes, prix_nuit_cents, total_cents,
    acompte_cents, commission_bps, commission_cents, part_proprietaire_cents, taux_id, total_cdf, acompte_cdf, solde_avant, expire_le)
VALUES ($1, $2, $3, $4::date, $5::date, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16::date, now() + $17)
RETURNING id`,
		n.Reference, n.Logement, n.Client, n.Arrivee, n.Depart, n.Personnes, n.PrixNuitCents, n.TotalCents,
		n.AcompteCents, n.CommissionBps, n.CommissionCents, n.PartProprietaireCents, n.Taux, n.TotalCDF, n.AcompteCDF,
		n.SoldeAvant, pgtype.Interval{Microseconds: int64(n.BlocageMinutes) * 60_000_000, Valid: true}).Scan(&id)
	if err != nil {
		return id, err
	}
	return id, t.evenement(ctx, id, "creee", n.Client)
}
