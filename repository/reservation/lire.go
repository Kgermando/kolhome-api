package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// Un blocage dépassé se lit « expiree » sans attendre la tâche de nettoyage. $1 = langue, $2 = client.
const selection = `
SELECT ` + colonnes + jointures + `
WHERE r.client_id = $2`

const colonnes = `r.id, r.reference,
       CASE WHEN r.statut = 'attente_acompte' AND r.expire_le <= now() THEN 'expiree' ELSE r.statut END,
       l.slug, coalesce(t.nom, fr.nom), q.nom, r.arrivee::text, r.depart::text, r.personnes,
       r.total_cents, r.total_cdf, r.acompte_cents, r.acompte_cdf, r.solde_avant::text, tc.jour::text, r.expire_le, r.cree_le`

const jointures = `
FROM reservations r
JOIN logements l ON l.id = r.logement_id
JOIN quartiers q ON q.id = l.quartier_id
JOIN logement_traductions fr ON fr.logement_id = l.id AND fr.langue = 'fr'
LEFT JOIN logement_traductions t ON t.logement_id = l.id AND t.langue = $1
LEFT JOIN taux_change tc ON tc.id = r.taux_id`

func lireReservation(ligne pgx.CollectableRow) (models.Reservation, error) {
	var r models.Reservation
	err := ligne.Scan(champs(&r)...)
	return r, err
}

func champs(r *models.Reservation) []any {
	return []any{&r.ID, &r.Reference, &r.Statut, &r.Logement.Slug, &r.Logement.Nom, &r.Logement.Quartier,
		&r.Arrivee, &r.Depart, &r.Personnes, &r.Total.Cents, &r.Total.CDF, &r.Acompte.Cents, &r.Acompte.CDF,
		&r.SoldeAvant, &r.JourTaux, &r.ExpireLe, &r.CreeLe}
}

func (r *Repository) DuClient(ctx context.Context, langue models.Langue, client uuid.UUID) ([]models.Reservation, error) {
	lignes, err := r.db.Query(ctx, selection+` ORDER BY r.cree_le DESC LIMIT 100`, string(langue), client)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, lireReservation)
}

// Trouver ne renvoie que les réservations de ce client ; nil sinon.
func (r *Repository) Trouver(ctx context.Context, langue models.Langue, client, id uuid.UUID) (*models.Reservation, []models.Paiement, error) {
	return trouver(ctx, r.db, selection+` AND r.id = $3`, langue, client, id)
}

// Trouver verrouille la réservation jusqu'à la fin de la transaction.
func (t Tx) Trouver(ctx context.Context, client, id uuid.UUID) (*models.Reservation, []models.Paiement, error) {
	return trouver(ctx, t.tx, selection+` AND r.id = $3 FOR UPDATE OF r`, models.Francais, client, id)
}

type lecteur interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func trouver(ctx context.Context, db lecteur, sql string, langue models.Langue, client, id uuid.UUID) (*models.Reservation, []models.Paiement, error) {
	lignes, err := db.Query(ctx, sql, string(langue), client, id)
	if err != nil {
		return nil, nil, err
	}
	res, err := pgx.CollectExactlyOneRow(lignes, lireReservation)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	paiements, err := paiementsDe(ctx, db, id)
	return &res, paiements, err
}
