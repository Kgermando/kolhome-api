// Package demo enregistre les annonces d'exemple de la démonstration locale.
package demo

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Annonce struct {
	Slug, Quartier, Type, Nom, NomAnglais, Description string
	Chambres, Capacite                                 int
	PrixNuitCents                                      int64
	Equipements                                        []string
	Photos                                             []Photo
}

type Photo struct {
	Piece, Chemin    string
	Largeur, Hauteur int
}

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) DejaPresente(ctx context.Context) (bool, error) {
	var presente bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM logements WHERE exemple)`).Scan(&presente)
	return presente, err
}

func (r *Repository) Creer(ctx context.Context, annonces []Annonce) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var proprietaire uuid.UUID
		err := tx.QueryRow(ctx, `
INSERT INTO utilisateurs (role, nom_complet, telephone) VALUES ('proprietaire', 'Compte d''exemple', '+243000000000')
ON CONFLICT (telephone) DO UPDATE SET modifie_le = now() RETURNING id`).Scan(&proprietaire)
		if err != nil {
			return err
		}
		for _, a := range annonces {
			if err := creer(ctx, tx, proprietaire, a); err != nil {
				return err
			}
		}
		return nil
	})
}

func creer(ctx context.Context, tx pgx.Tx, proprietaire uuid.UUID, a Annonce) error {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `
INSERT INTO logements (proprietaire_id, quartier_id, type, slug, statut, chambres, capacite, prix_nuit_cents, exemple, publie_le)
SELECT $1, id, $3, $4, 'publie', $5, $6, $7, true, now() FROM quartiers WHERE slug = $2 RETURNING id`,
		proprietaire, a.Quartier, a.Type, a.Slug, a.Chambres, a.Capacite, a.PrixNuitCents).Scan(&id)
	if err != nil {
		return err
	}
	lot := &pgx.Batch{}
	lot.Queue(`INSERT INTO logement_traductions (logement_id, langue, nom, description, relue) VALUES ($1, 'fr', $2, $3, true)`, id, a.Nom, a.Description)
	lot.Queue(`INSERT INTO logement_traductions (logement_id, langue, nom, description) VALUES ($1, 'en', $2, 'Sample listing for the local demo.')`, id, a.NomAnglais)
	lot.Queue(`INSERT INTO logement_equipements SELECT $1, id FROM equipements WHERE code = ANY($2)`, id, a.Equipements)
	for i, p := range a.Photos {
		lot.Queue(`INSERT INTO medias (logement_id, type, piece, chemin, largeur, hauteur, position) VALUES ($1, 'photo', $2, $3, $4, $5, $6)`,
			id, p.Piece, p.Chemin, p.Largeur, p.Hauteur, i)
	}
	return tx.SendBatch(ctx, lot).Close()
}

// RendreReservable donne aux exemples une commission et de faux numéros marchands, pour essayer tout le parcours.
func (r *Repository) RendreReservable(ctx context.Context) error {
	lot := &pgx.Batch{}
	lot.Queue(`UPDATE logements SET commission_bps = 1500, commission_fixee_par = proprietaire_id, commission_fixee_le = now()
WHERE exemple AND commission_bps IS NULL`)
	lot.Queue(`UPDATE operateurs_paiement SET numero = '000 000 00' || position, nom_marchand = 'EXEMPLE' WHERE numero IS NULL`)
	return r.db.SendBatch(ctx, lot).Close()
}
