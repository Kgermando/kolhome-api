// Package annonce porte les règles d'une annonce : saisie, photos, vérification et publication.
package annonce

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/annonce"
	"github.com/kgermando/kolhome-api/services/stockage"
)

type Service struct {
	depot    *depot.Repository
	stockage stockage.Stockage
	// Une image à la fois : la préparer prend beaucoup de mémoire.
	atelier chan struct{}
}

func New(d *depot.Repository, st stockage.Stockage) *Service {
	return &Service{depot: d, stockage: st, atelier: make(chan struct{}, 1)}
}

var (
	errAnnonce    = models.Introuvable("annonce_introuvable", "Cette annonce n'existe pas.")
	errVerrouille = models.Conflit("annonce_verrouillee", "Cette annonce est déjà envoyée ou en ligne. Demandez la modification à KolHome.")
)

// Auteur est la personne connectée. Un propriétaire ne voit et ne change que ses annonces.
type Auteur struct {
	ID    uuid.UUID
	Admin bool
}

func (a Auteur) filtre() *uuid.UUID {
	if a.Admin {
		return nil
	}
	return &a.ID
}

// peutModifier : le propriétaire ne change plus rien après l'envoi, sinon le badge « Vérifié » mentirait.
func (a Auteur) peutModifier(statut models.StatutAnnonce) bool {
	return a.Admin || statut == models.Brouillon
}

func (s *Service) Trouver(ctx context.Context, a Auteur, id uuid.UUID) (*models.Annonce, error) {
	annonce, err := s.depot.Trouver(ctx, a.filtre(), id)
	if err == nil && annonce == nil {
		return nil, errAnnonce
	}
	return annonce, err
}

func (s *Service) Creer(ctx context.Context, a Auteur, proprietaire uuid.UUID, saisie models.SaisieAnnonce) (*models.Annonce, error) {
	saisie, err := nettoyer(saisie)
	if err != nil {
		return nil, err
	}
	var id uuid.UUID
	err = s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		slug, err := tx.SlugLibre(ctx, adresse(saisie))
		if err != nil {
			return err
		}
		if id, err = tx.Creer(ctx, proprietaire, slug, saisie); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "creee", nil)
	})
	if err != nil {
		return nil, traduire(err)
	}
	return s.Trouver(ctx, a, id)
}

func (s *Service) Modifier(ctx context.Context, a Auteur, id uuid.UUID, saisie models.SaisieAnnonce) (*models.Annonce, error) {
	saisie, err := nettoyer(saisie)
	if err != nil {
		return nil, err
	}
	avant, err := s.Trouver(ctx, a, id)
	if err != nil {
		return nil, err
	}
	return s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) error {
		if !a.peutModifier(statut) {
			return errVerrouille
		}
		if base := adresse(saisie); !memeAdresse(avant.Slug, base) {
			slug, err := tx.SlugLibre(ctx, base)
			if err != nil {
				return err
			}
			if err := tx.ChangerSlug(ctx, id, slug); err != nil {
				return err
			}
		}
		if err := tx.Modifier(ctx, id, saisie); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "modifiee", nil)
	})
}

// ChangerPrix reste possible en ligne. Les réservations déjà faites gardent leur prix.
func (s *Service) ChangerPrix(ctx context.Context, a Auteur, id uuid.UUID, cents int64) (*models.Annonce, error) {
	if err := verifierPrix(cents); err != nil {
		return nil, err
	}
	return s.changer(ctx, a, id, func(tx depot.Tx, _ models.StatutAnnonce) error {
		if err := tx.ChangerPrix(ctx, id, cents); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "prix", map[string]any{"cents": cents})
	})
}

// changer verrouille l'annonce, applique la modification et renvoie l'annonce à jour.
func (s *Service) changer(ctx context.Context, a Auteur, id uuid.UUID, faire func(depot.Tx, models.StatutAnnonce) error) (*models.Annonce, error) {
	err := s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		statut, err := tx.Verrouiller(ctx, a.filtre(), id)
		if err != nil {
			return err
		}
		if statut == "" {
			return errAnnonce
		}
		return faire(tx, statut)
	})
	if err != nil {
		return nil, traduire(err)
	}
	return s.Trouver(ctx, a, id)
}

func traduire(err error) error {
	if errors.Is(err, depot.ErrQuartierInconnu) {
		return models.Invalide("quartier_inconnu", "Choisissez un quartier et un propriétaire de la liste.")
	}
	return err
}
