package utilisateur

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

// FiltreComptes : Statut vaut « actifs », « desactives » ou vide (tous).
type FiltreComptes struct {
	Role      string
	Statut    string
	Recherche string
	Limite    int
	Decalage  int
}

const conditionComptes = `
WHERE ($1 = '' OR u.role = $1)
  AND ($2 = '' OR u.actif = ($2 = 'actifs'))
  AND ($3 = '' OR strpos(lower(u.nom_complet || ' ' || u.telephone), lower($3)) > 0)`

// ListerComptes : les plus récents d'abord, avec la dernière connexion lue dans le journal.
func (r *Repository) ListerComptes(ctx context.Context, f FiltreComptes) ([]models.CompteGere, error) {
	lignes, err := r.db.Query(ctx, `
SELECT `+colonnes+`, u.actif, u.cree_le,
  (SELECT max(j.cree_le) FROM journal j
   WHERE j.auteur_id = u.id AND j.statut < 400
     AND j.action IN ('POST /auth/connexion', 'POST /auth/google', 'POST /auth/inscription'))
FROM utilisateurs u`+conditionComptes+`
ORDER BY u.cree_le DESC, u.id DESC LIMIT $4 OFFSET $5`, f.Role, f.Statut, f.Recherche, f.Limite, f.Decalage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(lignes, func(l pgx.CollectableRow) (models.CompteGere, error) {
		var c models.CompteGere
		return c, l.Scan(append(champs(&c.Utilisateur), &c.Actif, &c.CreeLe, &c.DerniereConnexion)...)
	})
}

func (r *Repository) CompterComptes(ctx context.Context, f FiltreComptes) (int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM utilisateurs u`+conditionComptes, f.Role, f.Statut, f.Recherche).Scan(&total)
	return total, err
}

// Il reste un admin actif autre que ce compte : sinon le dernier admin ne peut être ni rétrogradé ni désactivé.
const autreAdmin = `(u.role <> 'admin' OR EXISTS (SELECT 1 FROM utilisateurs a WHERE a.role = 'admin' AND a.actif AND a.id <> u.id))`

// ChangerRole renvoie faux si le compte n'existe pas ou s'il est le dernier admin actif.
// Le nouveau rôle vaut dès la requête suivante : il est relu à chaque requête.
func (r *Repository) ChangerRole(ctx context.Context, id uuid.UUID, role models.Role) (bool, error) {
	tag, err := r.db.Exec(ctx, `UPDATE utilisateurs u SET role = $2, modifie_le = now()
WHERE u.id = $1 AND ($2 = 'admin' OR `+autreAdmin+`)`, id, string(role))
	return tag.RowsAffected() == 1, err
}

// ChangerActif renvoie faux si le compte n'existe pas ou s'il est le dernier admin actif.
// Désactiver ferme toutes ses sessions.
func (r *Repository) ChangerActif(ctx context.Context, id uuid.UUID, actif bool) (bool, error) {
	var change bool
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE utilisateurs u SET actif = $2, modifie_le = now()
WHERE u.id = $1 AND ($2 OR `+autreAdmin+`)`, id, actif)
		if err != nil || tag.RowsAffected() != 1 {
			return err
		}
		change = true
		if actif {
			return nil
		}
		_, err = tx.Exec(ctx, `DELETE FROM sessions WHERE utilisateur_id = $1`, id)
		return err
	})
	return change, err
}
