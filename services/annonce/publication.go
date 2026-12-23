package annonce

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/annonce"
)

// Commission en points de base : de 15 % à 18 %.
const commissionMin, commissionMax = 1500, 1800

// Soumettre envoie l'annonce à l'équipe, qui la vérifie sur place.
func (s *Service) Soumettre(ctx context.Context, a Auteur, id uuid.UUID) (*models.Annonce, error) {
	return s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) error {
		if statut != models.Brouillon {
			return errVerrouille
		}
		if err := avecPhoto(ctx, tx, id); err != nil {
			return err
		}
		if err := tx.ChangerStatut(ctx, id, models.Soumise, nil); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "soumise", nil)
	})
}

func (s *Service) FixerCommission(ctx context.Context, a Auteur, id uuid.UUID, bps int) (*models.Annonce, error) {
	if bps < commissionMin || bps > commissionMax {
		return nil, models.Invalide("commission_invalide", "La commission doit être entre 15 % et 18 %.")
	}
	return s.changer(ctx, a, id, func(tx depot.Tx, _ models.StatutAnnonce) error {
		if err := tx.FixerCommission(ctx, id, a.ID, bps); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "commission", map[string]any{"bps": bps})
	})
}

// Verifier donne ou retire le badge « Vérifié par KolHome ».
func (s *Service) Verifier(ctx context.Context, a Auteur, id uuid.UUID, verifie bool) (*models.Annonce, error) {
	annonce, err := s.Trouver(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if annonce.Exemple {
		return nil, models.Conflit("exemple", "Une annonce d'exemple ne peut pas être vérifiée.")
	}
	return s.changer(ctx, a, id, func(tx depot.Tx, statut models.StatutAnnonce) error {
		if !verifie && statut == models.Publiee {
			return models.Conflit("suspendre_avant", "Suspendez l'annonce avant de retirer le badge.")
		}
		if err := tx.Verifier(ctx, id, a.ID, verifie); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "verification", map[string]any{"verifie": verifie})
	})
}

// ChangerStatut publie, suspend, renvoie au propriétaire ou archive.
func (s *Service) ChangerStatut(ctx context.Context, a Auteur, id uuid.UUID, vers models.StatutAnnonce, remarque string) (*models.Annonce, error) {
	annonce, err := s.Trouver(ctx, a, id)
	if err != nil {
		return nil, err
	}
	remarque = strings.TrimSpace(remarque)
	return s.changer(ctx, a, id, func(tx depot.Tx, depuis models.StatutAnnonce) error {
		if !passagePermis(depuis, vers) {
			return models.Conflit("statut_impossible", "Cette annonce a changé entre-temps. Rechargez la page.")
		}
		var note *string
		switch vers {
		case models.Publiee:
			if !annonce.Exemple && (annonce.CommissionBps == nil || !annonce.Verifie) {
				return models.Conflit("publication_incomplete", "Fixez la commission et vérifiez le logement avant de publier.")
			}
			if err := avecPhoto(ctx, tx, id); err != nil {
				return err
			}
		case models.Brouillon:
			if n := len([]rune(remarque)); n < 3 || n > 500 {
				return models.Invalide("remarque_requise", "Écrivez ce que le propriétaire doit corriger.")
			}
			note = &remarque
		case models.Archivee:
			n, err := tx.SejoursAVenir(ctx, id)
			if err != nil {
				return err
			}
			if n > 0 {
				return models.Conflit("sejours_a_venir", "Des clients ont encore réservé ce logement.")
			}
		}
		if err := tx.ChangerStatut(ctx, id, vers, note); err != nil {
			return err
		}
		return tx.Noter(ctx, id, a.ID, "statut", map[string]any{"de": depuis, "vers": vers, "remarque": remarque})
	})
}

func passagePermis(depuis, vers models.StatutAnnonce) bool {
	switch vers {
	case models.Publiee:
		return depuis == models.Soumise || depuis == models.Suspendue || depuis == models.Brouillon
	case models.Suspendue:
		return depuis == models.Publiee
	case models.Brouillon:
		return depuis == models.Soumise || depuis == models.Suspendue
	case models.Archivee:
		return depuis != models.Publiee && depuis != models.Archivee
	}
	return false
}

func avecPhoto(ctx context.Context, tx depot.Tx, id uuid.UUID) error {
	n, err := tx.CompterPhotos(ctx, id)
	if err == nil && n == 0 {
		return models.Conflit("photo_requise", "Ajoutez au moins une photo.")
	}
	return err
}
