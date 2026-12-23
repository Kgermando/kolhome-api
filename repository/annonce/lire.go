package annonce

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kgermando/kolhome-api/models"
)

const selection = `
SELECT l.id, l.slug, l.statut, l.type, fr.nom, fr.description, q.slug, q.nom, l.chambres, l.capacite, l.prix_nuit_cents,
       l.commission_bps, l.verifie_le IS NOT NULL, l.exemple, l.remarque, u.id, u.nom_complet, u.telephone,
       ARRAY(SELECT e.code FROM logement_equipements le JOIN equipements e ON e.id = le.equipement_id
             WHERE le.logement_id = l.id ORDER BY e.position)
FROM logements l
JOIN quartiers q ON q.id = l.quartier_id
JOIN utilisateurs u ON u.id = l.proprietaire_id
JOIN logement_traductions fr ON fr.logement_id = l.id AND fr.langue = 'fr'`

func lire(ligne pgx.CollectableRow) (models.Annonce, error) {
	a := models.Annonce{Photos: []models.Media{}, Traductions: []models.Traduction{}}
	err := ligne.Scan(&a.ID, &a.Slug, &a.Statut, &a.Type, &a.Nom, &a.Description, &a.Quartier.Slug, &a.Quartier.Nom,
		&a.Chambres, &a.Capacite, &a.PrixNuitCents, &a.CommissionBps, &a.Verifie, &a.Exemple, &a.Remarque,
		&a.Proprietaire.ID, &a.Proprietaire.Nom, &a.Proprietaire.Telephone, &a.Equipements)
	return a, err
}

// Trouver renvoie nil si l'annonce n'existe pas, ou n'est pas à ce propriétaire.
func (r *Repository) Trouver(ctx context.Context, proprietaire *uuid.UUID, id uuid.UUID) (*models.Annonce, error) {
	lignes, err := r.db.Query(ctx, selection+` WHERE l.id = $2 AND ($1::uuid IS NULL OR l.proprietaire_id = $1)`, proprietaire, id)
	if err != nil {
		return nil, err
	}
	annonces, err := pgx.CollectRows(lignes, lire)
	if err != nil || len(annonces) == 0 {
		return nil, err
	}
	if err := r.chargerPhotos(ctx, annonces); err != nil {
		return nil, err
	}
	return &annonces[0], r.chargerTraductions(ctx, &annonces[0])
}

func (r *Repository) chargerPhotos(ctx context.Context, annonces []models.Annonce) error {
	ids, rang := make([]uuid.UUID, len(annonces)), map[uuid.UUID]int{}
	for i, a := range annonces {
		ids[i], rang[a.ID] = a.ID, i
	}
	lignes, err := r.db.Query(ctx, `SELECT logement_id, id, type, piece, chemin, largeur, hauteur FROM medias
WHERE type = 'photo' AND logement_id = ANY($1) ORDER BY position, id`, ids)
	if err != nil {
		return err
	}
	var (
		logement uuid.UUID
		m        models.Media
	)
	_, err = pgx.ForEachRow(lignes, []any{&logement, &m.ID, &m.Type, &m.Piece, &m.Chemin, &m.Largeur, &m.Hauteur}, func() error {
		a := &annonces[rang[logement]]
		a.Photos = append(a.Photos, m)
		m = models.Media{}
		return nil
	})
	return err
}

// Verrouiller garde l'annonce jusqu'à la fin de la transaction et renvoie son statut. Vide si introuvable.
func (t Tx) Verrouiller(ctx context.Context, proprietaire *uuid.UUID, id uuid.UUID) (models.StatutAnnonce, error) {
	var statut models.StatutAnnonce
	err := t.tx.QueryRow(ctx, `SELECT statut FROM logements
WHERE id = $1 AND ($2::uuid IS NULL OR proprietaire_id = $2) FOR UPDATE`, id, proprietaire).Scan(&statut)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return statut, err
}
