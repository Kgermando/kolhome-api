package reservation

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func paiementsDe(ctx context.Context, db lecteur, reservation uuid.UUID) ([]models.Paiement, error) {
	lignes, err := db.Query(ctx, `SELECT type, operateur, reference, devise, montant_cents, montant_cdf, statut, motif_rejet, declare_le
FROM paiements WHERE reservation_id = $1 ORDER BY declare_le`, reservation)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.Paiement, error) {
		var p models.Paiement
		err := l.Scan(&p.Type, &p.Operateur, &p.Reference, &p.Devise, &p.Montant.Cents, &p.Montant.CDF, &p.Statut, &p.MotifRejet, &p.DeclareLe)
		return p, err
	})
}

func (t Tx) DeclarerPaiement(ctx context.Context, reservation, client uuid.UUID, p models.Paiement) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO paiements (reservation_id, type, operateur, reference, devise, montant_cents, montant_cdf)
VALUES ($1, $2, $3, $4, $5, $6, $7)`, reservation, p.Type, p.Operateur, p.Reference, p.Devise, p.Montant.Cents, p.Montant.CDF)
	if err != nil {
		return traduire(err)
	}
	return t.evenement(ctx, reservation, p.Type+"_declare", client)
}

func (t Tx) ChangerStatut(ctx context.Context, reservation, auteur uuid.UUID, statut models.StatutReservation) error {
	if _, err := t.tx.Exec(ctx, `UPDATE reservations SET statut = $2, modifie_le = now() WHERE id = $1`, reservation, string(statut)); err != nil {
		return err
	}
	return t.evenement(ctx, reservation, string(statut), auteur)
}

func (t Tx) LogementDe(ctx context.Context, reservation uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := t.tx.QueryRow(ctx, `SELECT logement_id FROM reservations WHERE id = $1`, reservation).Scan(&id)
	return id, err
}
