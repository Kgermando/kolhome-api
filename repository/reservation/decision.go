package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (r *Repository) PaiementsAVerifier(ctx context.Context) ([]models.PaiementAVerifier, error) {
	lignes, err := r.db.Query(ctx, `
SELECT p.id, r.id, r.reference, r.statut, fr.nom, r.arrivee::text, c.id, c.nom_complet, c.telephone,
       p.type, p.operateur, p.reference, p.devise, p.montant_cents, p.montant_cdf, p.statut, p.declare_le
FROM paiements p
JOIN reservations r ON r.id = p.reservation_id
JOIN utilisateurs c ON c.id = r.client_id
JOIN logement_traductions fr ON fr.logement_id = r.logement_id AND fr.langue = 'fr'
WHERE p.statut = 'a_verifier' ORDER BY p.declare_le`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.PaiementAVerifier, error) {
		var p models.PaiementAVerifier
		err := l.Scan(&p.ID, &p.ReservationID, &p.Reservation, &p.Statut, &p.Logement, &p.Arrivee,
			&p.Client.ID, &p.Client.Nom, &p.Client.Telephone,
			&p.Type, &p.Operateur, &p.Paiement.Reference, &p.Devise, &p.Montant.Cents, &p.Montant.CDF, &p.Paiement.Statut, &p.DeclareLe)
		return p, err
	})
}

// PaiementDe dit à quelle réservation et à quel client appartient un paiement.
type PaiementDe struct {
	Reservation, Client uuid.UUID
	Type                string
	Cents               int64
}

func (t Tx) PaiementDe(ctx context.Context, paiement uuid.UUID) (*PaiementDe, error) {
	var p PaiementDe
	err := t.tx.QueryRow(ctx, `SELECT r.id, r.client_id, p.type, p.montant_cents
FROM paiements p JOIN reservations r ON r.id = p.reservation_id WHERE p.id = $1`, paiement).
		Scan(&p.Reservation, &p.Client, &p.Type, &p.Cents)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// DeciderPaiement renvoie faux si quelqu'un a déjà décidé.
func (t Tx) DeciderPaiement(ctx context.Context, paiement, auteur uuid.UUID, statut string, motif *string) (bool, error) {
	res, err := t.tx.Exec(ctx, `UPDATE paiements SET statut = $3, motif_rejet = $4, decide_par = $2, decide_le = now()
WHERE id = $1 AND statut = 'a_verifier'`, paiement, auteur, statut, motif)
	return res.RowsAffected() == 1, err
}

func (t Tx) Noter(ctx context.Context, reservation, auteur uuid.UUID, evenement string) error {
	return t.evenement(ctx, reservation, evenement, auteur)
}
