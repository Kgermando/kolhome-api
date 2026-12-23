package annonce

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// ErrQuartierInconnu : le quartier ou le propriétaire choisi n'existe pas, ou n'est plus proposé.
var ErrQuartierInconnu = errors.New("quartier inconnu")

func (t Tx) Creer(ctx context.Context, proprietaire uuid.UUID, slug string, s models.SaisieAnnonce) (uuid.UUID, error) {
	var id uuid.UUID
	err := t.tx.QueryRow(ctx, `
INSERT INTO logements (proprietaire_id, quartier_id, type, slug, chambres, capacite, prix_nuit_cents)
SELECT $1, id, $3, $4, $5, $6, $7 FROM quartiers WHERE slug = $2 AND actif
    AND EXISTS (SELECT 1 FROM utilisateurs WHERE id = $1 AND role = 'proprietaire') RETURNING id`,
		proprietaire, s.Quartier, s.Type, slug, s.Chambres, s.Capacite, s.PrixNuitCents).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, ErrQuartierInconnu
	}
	if err != nil {
		return id, err
	}
	return id, t.contenu(ctx, id, s)
}

// ChangerSlug ne sert que pour une annonce jamais publiée : un lien partagé reste bon.
func (t Tx) ChangerSlug(ctx context.Context, id uuid.UUID, slug string) error {
	_, err := t.tx.Exec(ctx, `UPDATE logements SET slug = $2 WHERE id = $1 AND publie_le IS NULL`, id, slug)
	return err
}

func (t Tx) Modifier(ctx context.Context, id uuid.UUID, s models.SaisieAnnonce) error {
	res, err := t.tx.Exec(ctx, `
UPDATE logements l SET quartier_id = q.id, type = $3, chambres = $4, capacite = $5, prix_nuit_cents = $6, modifie_le = now()
FROM quartiers q WHERE l.id = $1 AND q.slug = $2`, id, s.Quartier, s.Type, s.Chambres, s.Capacite, s.PrixNuitCents)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrQuartierInconnu
	}
	return t.contenu(ctx, id, s)
}

func (t Tx) contenu(ctx context.Context, id uuid.UUID, s models.SaisieAnnonce) error {
	lot := &pgx.Batch{}
	lot.Queue(`INSERT INTO logement_traductions (logement_id, langue, nom, description, relue) VALUES ($1, 'fr', $2, $3, true)
ON CONFLICT (logement_id, langue) DO UPDATE SET nom = excluded.nom, description = excluded.description, modifie_le = now()`, id, s.Nom, s.Description)
	lot.Queue(`DELETE FROM logement_equipements WHERE logement_id = $1`, id)
	lot.Queue(`INSERT INTO logement_equipements SELECT $1, id FROM equipements WHERE code = ANY($2)`, id, s.Equipements)
	return t.tx.SendBatch(ctx, lot).Close()
}

// SlugLibre ajoute « -2 », « -3 »… si l'adresse existe ou a existé.
func (t Tx) SlugLibre(ctx context.Context, base string) (string, error) {
	// Un seul choix d'adresse à la fois.
	if _, err := t.tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('logements.slug'))`); err != nil {
		return "", err
	}
	for n := 1; ; n++ {
		slug := base
		if n > 1 {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		var pris bool
		err := t.tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM logements WHERE slug = $1)
    OR EXISTS (SELECT 1 FROM logement_anciens_slugs WHERE slug = $1)`, slug).Scan(&pris)
		if err != nil || !pris {
			return slug, err
		}
	}
}

func (t Tx) ChangerPrix(ctx context.Context, id uuid.UUID, cents int64) error {
	_, err := t.tx.Exec(ctx, `UPDATE logements SET prix_nuit_cents = $2, modifie_le = now() WHERE id = $1`, id, cents)
	return err
}

func (t Tx) FixerCommission(ctx context.Context, id, auteur uuid.UUID, bps int) error {
	_, err := t.tx.Exec(ctx, `UPDATE logements SET commission_bps = $3, commission_fixee_par = $2, commission_fixee_le = now(),
    modifie_le = now() WHERE id = $1`, id, auteur, bps)
	return err
}

// Verifier donne ou retire le badge « Vérifié par KolHome ».
func (t Tx) Verifier(ctx context.Context, id, auteur uuid.UUID, verifie bool) error {
	_, err := t.tx.Exec(ctx, `UPDATE logements SET verifie_par = CASE WHEN $3 THEN $2::uuid END,
    verifie_le = CASE WHEN $3 THEN now() END, modifie_le = now() WHERE id = $1`, id, auteur, verifie)
	return err
}

func (t Tx) ChangerStatut(ctx context.Context, id uuid.UUID, statut models.StatutAnnonce, remarque *string) error {
	_, err := t.tx.Exec(ctx, `UPDATE logements SET statut = $2, remarque = $3, modifie_le = now(),
    publie_le = CASE WHEN $2 = 'publie' THEN coalesce(publie_le, now()) ELSE publie_le END WHERE id = $1`, id, string(statut), remarque)
	return err
}

// SejoursAVenir compte les réservations en cours ou à venir.
func (t Tx) SejoursAVenir(ctx context.Context, id uuid.UUID) (int, error) {
	var n int
	err := t.tx.QueryRow(ctx, `SELECT count(*) FROM occupations
WHERE logement_id = $1 AND reservation_id IS NOT NULL AND upper(periode) > (now() AT TIME ZONE 'Africa/Lubumbashi')::date`, id).Scan(&n)
	return n, err
}

func (t Tx) Noter(ctx context.Context, id, auteur uuid.UUID, evenement string, details map[string]any) error {
	if details == nil {
		details = map[string]any{}
	}
	_, err := t.tx.Exec(ctx, `INSERT INTO logement_evenements (logement_id, auteur_id, type, details) VALUES ($1, $2, $3, $4)`, id, auteur, evenement, details)
	return err
}
