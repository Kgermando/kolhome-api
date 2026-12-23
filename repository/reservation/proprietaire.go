package reservation

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// DuProprietaire ne montre que les séjours dont l'acompte a été reçu. Une annulation y reste, avec la part
// qui revient au propriétaire (0 si tout a été remboursé).
func (r *Repository) DuProprietaire(ctx context.Context, proprietaire uuid.UUID) ([]models.ReservationProprietaire, error) {
	lignes, err := r.db.Query(ctx, `
SELECT r.id, r.reference, r.statut, fr.nom, c.nom_complet, r.arrivee::text, r.depart::text, r.personnes,
       r.total_cents, `+Commission+`, `+Part+`, r.reversement_id IS NOT NULL
FROM reservations r
JOIN logements l ON l.id = r.logement_id
JOIN logement_traductions fr ON fr.logement_id = l.id AND fr.langue = 'fr'
JOIN utilisateurs c ON c.id = r.client_id
WHERE l.proprietaire_id = $1 AND (r.statut = 'confirmee' OR (r.statut = 'annulee'
    AND EXISTS (SELECT 1 FROM paiements pg WHERE pg.reservation_id = r.id AND pg.statut = 'confirme')))
ORDER BY r.arrivee DESC LIMIT 200`, proprietaire)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.ReservationProprietaire])
}

// AppartientA vérifie le propriétaire d'un logement.
func (t Tx) AppartientA(ctx context.Context, logement, proprietaire uuid.UUID) (bool, error) {
	var oui bool
	err := t.tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM logements WHERE id = $1 AND proprietaire_id = $2)`, logement, proprietaire).Scan(&oui)
	return oui, err
}

// Bloquer retire des dates de la vente, sans réservation.
func (t Tx) Bloquer(ctx context.Context, logement uuid.UUID, p models.Periode) error {
	_, err := t.tx.Exec(ctx, `INSERT INTO occupations (logement_id, periode) VALUES ($1, daterange($2::date, $3::date))`, logement, p.Debut, p.Fin)
	return traduire(err)
}

// Debloquer ne touche jamais aux dates d'un client.
func (t Tx) Debloquer(ctx context.Context, logement, occupation uuid.UUID) error {
	_, err := t.tx.Exec(ctx, `DELETE FROM occupations WHERE id = $1 AND logement_id = $2 AND reservation_id IS NULL`, occupation, logement)
	return err
}

func (t Tx) Dates(ctx context.Context, logement uuid.UUID) ([]models.DateBloquee, error) {
	lignes, err := t.tx.Query(ctx, `
SELECT o.id, lower(o.periode)::text, upper(o.periode)::text, o.reservation_id IS NOT NULL
FROM occupations o LEFT JOIN reservations r ON r.id = o.reservation_id
WHERE o.logement_id = $1 AND upper(o.periode) > (now() AT TIME ZONE 'Africa/Lubumbashi')::date
  AND (r.id IS NULL OR r.statut <> 'attente_acompte' OR r.expire_le > now())
ORDER BY 2`, logement)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.DateBloquee])
}
