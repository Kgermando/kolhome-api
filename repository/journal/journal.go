// Package journal écrit et lit le journal des actions.
package journal

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kgermando/kolhome-api/models"
)

type Repository struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Nouvelle : ce qu'on écrit pour une requête terminée.
type Nouvelle struct {
	Auteur *uuid.UUID
	Action string
	Statut int
	Cible  *uuid.UUID
	Detail string
	IP     string
}

func (r *Repository) Ajouter(ctx context.Context, n Nouvelle) error {
	_, err := r.db.Exec(ctx, `INSERT INTO journal (auteur_id, action, statut, cible_id, detail, ip) VALUES ($1, $2, $3, $4, $5, $6)`,
		n.Auteur, n.Action, n.Statut, n.Cible, n.Detail, n.IP)
	return err
}

// Filtre : Compte garde les lignes dont le compte est l'auteur ou la cible.
// Connexions seules ou actions seules selon Type (« connexions », « actions », vide : tout).
type Filtre struct {
	Compte   *uuid.UUID
	Type     string
	Limite   int
	Decalage int
}

const condition = `
WHERE ($1::uuid IS NULL OR j.auteur_id = $1 OR j.cible_id = $1)
  AND ($2 = '' OR ($2 = 'connexions') = (j.action LIKE 'POST /auth/%'))`

func (r *Repository) Lister(ctx context.Context, f Filtre) ([]models.EntreeJournal, error) {
	lignes, err := r.db.Query(ctx, `
SELECT j.id, j.cree_le, j.action, j.statut, j.cible_id, j.detail, j.ip, u.id, u.nom_complet, u.role
FROM journal j LEFT JOIN utilisateurs u ON u.id = j.auteur_id`+condition+`
ORDER BY j.cree_le DESC, j.id DESC LIMIT $3 OFFSET $4`, f.Compte, f.Type, f.Limite, f.Decalage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.EntreeJournal, error) {
		var (
			e    models.EntreeJournal
			id   *uuid.UUID
			nom  *string
			role *models.Role
		)
		if err := l.Scan(&e.ID, &e.CreeLe, &e.Action, &e.Statut, &e.Cible, &e.Detail, &e.IP, &id, &nom, &role); err != nil {
			return e, err
		}
		if id != nil {
			e.Auteur = &models.AuteurAction{ID: *id, Nom: *nom, Role: *role}
		}
		return e, nil
	})
}

func (r *Repository) Compter(ctx context.Context, f Filtre) (int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM journal j`+condition, f.Compte, f.Type).Scan(&total)
	return total, err
}
