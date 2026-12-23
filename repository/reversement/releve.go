package reversement

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/repository/reservation"
)

// Releve renvoie nil si le versement n'existe pas, ou n'est pas à ce propriétaire (proprietaire nil : l'équipe).
func (r *Repository) Releve(ctx context.Context, id uuid.UUID, proprietaire *uuid.UUID) (*models.Releve, error) {
	var v models.Releve
	err := r.db.QueryRow(ctx, `
SELECT u.id, u.nom_complet, u.telephone, v.montant_cents, v.operateur, v.reference, v.cree_le
FROM reversements v JOIN utilisateurs u ON u.id = v.proprietaire_id
WHERE v.id = $1 AND ($2::uuid IS NULL OR v.proprietaire_id = $2)`, id, proprietaire).
		Scan(&v.Proprietaire.ID, &v.Proprietaire.Nom, &v.Proprietaire.Telephone, &v.MontantCents, &v.Operateur, &v.Reference, &v.Le)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lignes, err := r.db.Query(ctx, `
SELECT r.reference, fr.nom, r.arrivee::text, r.depart::text, r.statut, `+reservation.Commission+`, `+reservation.Part+`
FROM reservations r JOIN logement_traductions fr ON fr.logement_id = r.logement_id AND fr.langue = 'fr'
WHERE r.reversement_id = $1 ORDER BY r.arrivee`, id)
	if err != nil {
		return nil, err
	}
	v.Sejours, err = pgx.CollectRows(lignes, pgx.RowToStructByPos[models.SejourReverse])
	return &v, err
}
