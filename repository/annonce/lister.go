package annonce

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// Filtre : Proprietaire vaut nil pour l'équipe, Statut est vide pour tout.
type Filtre struct {
	Proprietaire *uuid.UUID
	Statut       string
	Limite       int
	Decalage     int
}

const condition = `
WHERE ($1::uuid IS NULL OR l.proprietaire_id = $1) AND ($2 = '' OR l.statut = $2)`

// Lister renvoie une page d'annonces. Les annonces à vérifier viennent d'abord.
func (r *Repository) Lister(ctx context.Context, f Filtre) ([]models.Annonce, error) {
	lignes, err := r.db.Query(ctx, selection+condition+`
ORDER BY l.statut = 'soumis' DESC, l.cree_le DESC, l.id LIMIT $3 OFFSET $4`,
		f.Proprietaire, f.Statut, f.Limite, f.Decalage)
	if err != nil {
		return nil, err
	}
	annonces, err := pgx.CollectRows(lignes, lire)
	if err != nil {
		return nil, err
	}
	return annonces, r.chargerPhotos(ctx, annonces)
}

// Compter renvoie le nombre d'annonces du filtre, toutes pages confondues.
func (r *Repository) Compter(ctx context.Context, f Filtre) (int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM logements l`+condition, f.Proprietaire, f.Statut).Scan(&total)
	return total, err
}
