package annonce

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/annonce"
)

// Traduire : réservé à KolHome. Le propriétaire écrit en français, l'équipe traduit.
func (s *Service) Traduire(ctx context.Context, a Auteur, id uuid.UUID, langue models.Langue, t models.SaisieTraduction) (*models.Annonce, error) {
	if !a.Admin {
		return nil, errAnnonce
	}
	if langue != models.Anglais && langue != models.Swahili {
		return nil, models.Invalide("langue_invalide", "Choisissez l'anglais ou le swahili.")
	}
	t, err := nettoyerTraduction(t)
	if err != nil {
		return nil, err
	}
	return s.changer(ctx, a, id, func(tx depot.Tx, _ models.StatutAnnonce) error {
		if t.Nom == "" {
			if err := tx.RetirerTraduction(ctx, id, langue); err != nil {
				return err
			}
		} else if err := tx.Traduire(ctx, id, langue, t); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "traduction", map[string]any{"langue": langue, "relue": t.Relue})
	})
}

// nettoyerTraduction : mêmes limites que le texte français. Un nom vide veut dire « pas de traduction ».
func nettoyerTraduction(t models.SaisieTraduction) (models.SaisieTraduction, error) {
	t.Nom = strings.Join(strings.Fields(t.Nom), " ")
	t.Description = strings.TrimSpace(t.Description)
	nom := utf8.RuneCountInString(t.Nom)
	switch {
	case nom == 0 && t.Description != "":
		return t, models.Invalide("nom_annonce_invalide", "Écrivez aussi le nom traduit.")
	case nom == 0:
		return t, nil
	case nom < nomMin || nom > nomMax:
		return t, models.Invalide("nom_annonce_invalide", "Le nom doit avoir entre 3 et 80 caractères.")
	case utf8.RuneCountInString(t.Description) > descriptionMax:
		return t, models.Invalide("description_longue", "La description dépasse 2 000 caractères.")
	}
	return t, nil
}
