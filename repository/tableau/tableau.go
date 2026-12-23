// Package tableau compte ce qu'affichent les tableaux de bord.
package tableau

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/repository/reservation"
	"github.com/kgermando/kolhome-api/repository/reversement"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const (
	jour = `(now() AT TIME ZONE 'Africa/Lubumbashi')::date`
	// Réservations dont l'arrivée tombe ce mois-ci.
	duMois = `date_trunc('month', r.arrivee) = date_trunc('month', ` + jour + `)`
)

func (r *Repository) Admin(ctx context.Context) (models.TableauAdmin, error) {
	var t models.TableauAdmin
	err := r.db.QueryRow(ctx, `SELECT
    (SELECT count(*) FROM paiements WHERE statut = 'a_verifier'),
    (SELECT count(*) FROM remboursements WHERE statut = 'a_faire'),
    (SELECT count(*) FROM logements WHERE statut = 'soumis'),
    (SELECT count(*) FROM reservations r WHERE `+reservation.EnRetard+`),
    (SELECT count(*) FROM taux_change WHERE statut = 'suspect'),
    (SELECT count(DISTINCT l.proprietaire_id) FROM reservations r JOIN logements l ON l.id = r.logement_id WHERE `+reversement.Du+`),
    (SELECT count(*) FROM logements WHERE statut = 'publie'),
    (SELECT count(*) FROM reservations r WHERE r.statut = 'confirmee' AND `+duMois+`),
    (SELECT coalesce(sum(p.montant_cents), 0)::bigint FROM paiements p WHERE p.statut = 'confirme'
        AND date_trunc('month', p.decide_le AT TIME ZONE 'Africa/Lubumbashi') = date_trunc('month', `+jour+`::timestamp)),
    (SELECT coalesce(sum(`+reservation.Commission+`), 0)::bigint FROM reservations r WHERE r.statut IN ('confirmee', 'annulee') AND `+duMois+`)`).
		Scan(&t.PaiementsAVerifier, &t.RemboursementsAFaire, &t.AnnoncesAVerifier, &t.SoldesEnRetard, &t.TauxSuspects,
			&t.ProprietairesAPayer, &t.LogementsPublies, &t.SejoursMois, &t.EncaisseMoisCents, &t.CommissionMoisCents)
	if err != nil {
		return t, err
	}
	lignes, err := r.db.Query(ctx, `
SELECT r.id, r.arrivee::text, fr.nom, c.nom_complet, c.telephone, r.personnes
FROM reservations r JOIN utilisateurs c ON c.id = r.client_id
JOIN logement_traductions fr ON fr.logement_id = r.logement_id AND fr.langue = 'fr'
WHERE r.statut = 'confirmee' AND r.arrivee BETWEEN `+jour+` AND `+jour+` + 1 ORDER BY r.arrivee, fr.nom`)
	if err != nil {
		return t, err
	}
	t.Arrivees, err = pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Arrivee])
	return t, err
}

func (r *Repository) Proprietaire(ctx context.Context, id uuid.UUID) (models.TableauProprietaire, error) {
	var t models.TableauProprietaire
	err := r.db.QueryRow(ctx, `SELECT
    (SELECT coalesce(sum(`+reservation.Part+`), 0)::bigint FROM reservations r JOIN logements l ON l.id = r.logement_id
        WHERE l.proprietaire_id = $1 AND `+reservation.Partagee+` AND r.reversement_id IS NULL),
    (SELECT coalesce(sum(montant_cents), 0)::bigint FROM reversements WHERE proprietaire_id = $1),
    (SELECT count(*) FROM reservations r JOIN logements l ON l.id = r.logement_id
        WHERE l.proprietaire_id = $1 AND r.statut = 'confirmee' AND r.depart > `+jour+`),
    (SELECT count(*) FROM logements WHERE proprietaire_id = $1 AND statut = 'publie'),
    (SELECT count(*) FROM logements WHERE proprietaire_id = $1 AND statut = 'brouillon' AND remarque IS NOT NULL)`, id).
		Scan(&t.ARecevoirCents, &t.RecuCents, &t.SejoursAVenir, &t.LogementsPublies, &t.AnnoncesACorriger)
	return t, err
}
