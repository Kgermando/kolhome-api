package reservation

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
	"github.com/kgermando/kolhome-api/utils"
)

// annulation dit si le client peut annuler, et ce qui lui serait remboursé : un pourcentage de ce
// qu'il a déjà payé, selon le temps restant avant l'arrivée.
func annulation(r models.Reservation, paiements []models.Paiement, g models.Reglages, maintenant time.Time) models.Annulation {
	if r.Statut == models.AttenteAcompte {
		return models.Annulation{Possible: true}
	}
	enVerification := slices.ContainsFunc(paiements, func(p models.Paiement) bool { return p.Statut == "a_verifier" })
	arrivee, err := time.ParseInLocation(utils.FormatJour, r.Arrivee, utils.Kolwezi)
	if err != nil || r.Statut != models.Confirmee || enVerification {
		return models.Annulation{}
	}
	reste := arrivee.Add(time.Duration(g.HeureArrivee) * time.Hour).Sub(maintenant)
	if reste <= 0 {
		return models.Annulation{}
	}
	return models.Annulation{Possible: true, RemboursementCents: paye(paiements) * int64(pourcentage(reste, g)) / 100}
}

func pourcentage(reste time.Duration, g models.Reglages) int {
	switch {
	case reste >= time.Duration(g.RemboursementTotalHeures)*time.Hour:
		return 100
	case reste >= time.Duration(g.RemboursementPartielHeures)*time.Hour:
		return g.RemboursementPartielPct
	default:
		return 0
	}
}

func (s *Service) Annuler(ctx context.Context, langue models.Langue, client, id uuid.UUID) (*models.ReservationDetail, error) {
	reglages, err := s.reglages.Lire(ctx)
	if err != nil {
		return nil, err
	}
	err = s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		r, paiements, err := tx.Trouver(ctx, client, id)
		if err != nil {
			return err
		}
		if r == nil {
			return errReservation
		}
		a := annulation(*r, paiements, reglages, s.maintenant())
		if !a.Possible {
			return models.Conflit("annulation_impossible", "Cette réservation ne peut plus être annulée ici. Contactez-nous.")
		}
		if err := tx.ChangerStatut(ctx, id, client, models.Annulee); err != nil {
			return err
		}
		if a.RemboursementCents > 0 {
			if err := tx.DemanderRemboursement(ctx, id, a.RemboursementCents, "annulation_client"); err != nil {
				return err
			}
		}
		return tx.Liberer(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return s.Trouver(ctx, langue, client, id)
}
