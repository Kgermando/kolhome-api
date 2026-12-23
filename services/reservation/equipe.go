package reservation

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
)

const parPageEquipe = 30

func (s *Service) PourEquipe(ctx context.Context, statut, recherche string, page int) ([]models.ReservationEquipe, error) {
	return s.depot.PourEquipe(ctx, depot.FiltreEquipe{Statut: statut, Recherche: recherche, Limite: parPageEquipe, Decalage: (page - 1) * parPageEquipe})
}

func (s *Service) UnePourEquipe(ctx context.Context, id uuid.UUID) (*models.ReservationEquipeDetail, error) {
	r, paiements, err := s.depot.UnePourEquipe(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errReservation
	}
	remboursements, err := s.depot.Remboursements(ctx, id)
	if err != nil {
		return nil, err
	}
	return &models.ReservationEquipeDetail{ReservationEquipe: *r, Paiements: paiements, Remboursements: remboursements,
		Annulable: annulable(r.Statut, paiements, r.Reversee)}, nil
}

// annulable : pas pendant la vérification d'un paiement, ni après le versement au propriétaire.
func annulable(statut models.StatutReservation, paiements []models.Paiement, reversee bool) bool {
	return (statut == models.Confirmee || statut == models.AttenteAcompte) && !reversee &&
		!slices.ContainsFunc(paiements, func(p models.Paiement) bool { return p.Statut == "a_verifier" })
}

// AnnulerPourLeClient sert quand le logement n'est plus disponible : tout ce que le client a payé est rendu.
func (s *Service) AnnulerPourLeClient(ctx context.Context, equipe, id uuid.UUID) error {
	return s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		client, err := tx.Client(ctx, id)
		if err != nil {
			return err
		}
		r, paiements, err := tx.Trouver(ctx, client, id)
		if err != nil {
			return err
		}
		if r == nil {
			return errReservation
		}
		reversee, err := tx.Reversee(ctx, id)
		if err != nil {
			return err
		}
		if !annulable(r.Statut, paiements, reversee) {
			return models.Conflit("annulation_impossible", "Cette réservation ne peut pas être annulée. Vérifiez d'abord ses paiements.")
		}
		if err := tx.ChangerStatut(ctx, id, equipe, models.Annulee); err != nil {
			return err
		}
		if cents := paye(paiements); cents > 0 {
			if err := tx.DemanderRemboursement(ctx, id, cents, "annulation_kolhome"); err != nil {
				return err
			}
		}
		return tx.Liberer(ctx, id)
	})
}

func (s *Service) RemboursementsAFaire(ctx context.Context) ([]models.RemboursementAFaire, error) {
	return s.depot.RemboursementsAFaire(ctx)
}

func (s *Service) MarquerRembourse(ctx context.Context, equipe, id uuid.UUID) error {
	fait, err := s.depot.MarquerRembourse(ctx, id, equipe)
	if err == nil && !fait {
		return models.Conflit("deja_fait", "Ce remboursement est déjà marqué comme fait.")
	}
	return err
}

// paye additionne les paiements reçus.
func paye(paiements []models.Paiement) (cents int64) {
	for _, p := range paiements {
		if p.Statut == "confirme" {
			cents += p.Montant.Cents
		}
	}
	return cents
}
