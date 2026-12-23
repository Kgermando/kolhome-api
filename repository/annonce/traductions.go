package annonce

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (r *Repository) chargerTraductions(ctx context.Context, a *models.Annonce) error {
	lignes, err := r.db.Query(ctx, `
SELECT t.langue, t.nom, t.description, t.relue, fr.modifie_le > t.modifie_le
FROM logement_traductions t
JOIN logement_traductions fr ON fr.logement_id = t.logement_id AND fr.langue = 'fr'
WHERE t.logement_id = $1 AND t.langue <> 'fr' ORDER BY t.langue`, a.ID)
	if err != nil {
		return err
	}
	a.Traductions, err = pgx.CollectRows(lignes, pgx.RowToStructByPos[models.Traduction])
	return err
}

// Traduire enregistre ou remplace la traduction d'une langue autre que le français.
func (t Tx) Traduire(ctx context.Context, id uuid.UUID, langue models.Langue, s models.SaisieTraduction) error {
	_, err := t.tx.Exec(ctx, `
INSERT INTO logement_traductions (logement_id, langue, nom, description, relue) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (logement_id, langue) DO UPDATE
SET nom = excluded.nom, description = excluded.description, relue = excluded.relue, modifie_le = now()`,
		id, string(langue), s.Nom, s.Description, s.Relue)
	return err
}

// RetirerTraduction : le site montre de nouveau le texte français dans cette langue.
func (t Tx) RetirerTraduction(ctx context.Context, id uuid.UUID, langue models.Langue) error {
	_, err := t.tx.Exec(ctx, `DELETE FROM logement_traductions WHERE logement_id = $1 AND langue = $2 AND langue <> 'fr'`, id, string(langue))
	return err
}
