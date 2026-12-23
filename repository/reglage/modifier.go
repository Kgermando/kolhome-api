package reglage

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

func (r *Repository) ChangerWhatsApp(ctx context.Context, numero *string, auteur uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE reglages SET whatsapp = $1, modifie_par = $2, modifie_le = now()`, numero, auteur)
	return err
}

// TousOperateurs renvoie aussi ceux dont le numéro marchand manque encore.
func (r *Repository) TousOperateurs(ctx context.Context) ([]models.OperateurReglage, error) {
	lignes, err := r.db.Query(ctx, `SELECT code, nom, numero, nom_marchand FROM operateurs_paiement ORDER BY position`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, pgx.RowToStructByPos[models.OperateurReglage])
}

func (r *Repository) ChangerOperateur(ctx context.Context, code string, numero, nomMarchand *string) error {
	_, err := r.db.Exec(ctx, `UPDATE operateurs_paiement SET numero = $2, nom_marchand = $3 WHERE code = $1`, code, numero, nomMarchand)
	return err
}
