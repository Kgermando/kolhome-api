package reservation

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (t Tx) DemanderRemboursement(ctx context.Context, reservation uuid.UUID, cents int64, motif string) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO remboursements (reservation_id, montant_cents, motif) VALUES ($1, $2, $3)`, reservation, cents, motif)
	return err
}

func (r *Repository) Remboursements(ctx context.Context, reservation uuid.UUID) ([]models.Remboursement, error) {
	lignes, err := r.db.Query(ctx, `SELECT montant_cents, statut FROM remboursements WHERE reservation_id = $1 ORDER BY cree_le`, reservation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Remboursement])
}

func (r *Repository) RemboursementsAFaire(ctx context.Context) ([]models.RemboursementAFaire, error) {
	lignes, err := r.db.Query(ctx, `
SELECT b.id, r.id, r.reference, c.id, c.nom_complet, c.telephone, b.montant_cents, b.motif, b.cree_le
FROM remboursements b JOIN reservations r ON r.id = b.reservation_id JOIN utilisateurs c ON c.id = r.client_id
WHERE b.statut = 'a_faire' ORDER BY b.cree_le`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.RemboursementAFaire, error) {
		var b models.RemboursementAFaire
		err := l.Scan(&b.ID, &b.ReservationID, &b.Reservation, &b.Client.ID, &b.Client.Nom, &b.Client.Telephone, &b.MontantCents, &b.Motif, &b.CreeLe)
		return b, err
	})
}

// MarquerRembourse renvoie faux si c'était déjà fait.
func (r *Repository) MarquerRembourse(ctx context.Context, id, auteur uuid.UUID) (bool, error) {
	res, err := r.db.Exec(ctx, `UPDATE remboursements SET statut = 'fait', fait_par = $2, fait_le = now()
WHERE id = $1 AND statut = 'a_faire'`, id, auteur)
	return res.RowsAffected() == 1, err
}
