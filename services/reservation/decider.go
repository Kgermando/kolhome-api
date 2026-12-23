package reservation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
)

const motifMax = 300

var (
	errPaiement   = models.Introuvable("paiement_introuvable", "Ce paiement n'existe pas.")
	errDejaDecide = models.Conflit("deja_decide", "Quelqu'un a déjà traité ce paiement.")
	errMotif      = models.Invalide("motif_requis", "Écrivez le motif, le client le lira.")
)

func (s *Service) PaiementsAVerifier(ctx context.Context) ([]models.PaiementAVerifier, error) {
	return s.depot.PaiementsAVerifier(ctx)
}

// ConfirmerPaiement : l'argent est arrivé sur le compte marchand.
func (s *Service) ConfirmerPaiement(ctx context.Context, equipe, paiement uuid.UUID) error {
	return s.decider(ctx, equipe, paiement, "confirme", nil, func(tx depot.Tx, r models.Reservation, p depot.PaiementDe) error {
		switch {
		case p.Type == "acompte" && r.Statut == models.AcompteAVerifier:
			return tx.ChangerStatut(ctx, r.ID, equipe, models.Confirmee)
		case p.Type == "solde" && r.Statut == models.Confirmee:
			return nil
		}
		// Payé trop tard, les dates sont parties : tout est rendu.
		return tx.DemanderRemboursement(ctx, r.ID, p.Cents, "dates_reprises")
	})
}

// RejeterPaiement : l'argent n'est pas arrivé. Un acompte rejeté libère les dates.
func (s *Service) RejeterPaiement(ctx context.Context, equipe, paiement uuid.UUID, motif string) error {
	motif, err := lireMotif(motif)
	if err != nil {
		return err
	}
	return s.decider(ctx, equipe, paiement, "rejete", &motif, func(tx depot.Tx, r models.Reservation, p depot.PaiementDe) error {
		if p.Type != "acompte" || r.Statut != models.AcompteAVerifier {
			return nil
		}
		if err := tx.ChangerStatut(ctx, r.ID, equipe, models.Rejetee); err != nil {
			return err
		}
		return tx.Liberer(ctx, r.ID)
	})
}

func (s *Service) decider(ctx context.Context, equipe, paiement uuid.UUID, statut string, motif *string, suite func(depot.Tx, models.Reservation, depot.PaiementDe) error) error {
	return s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		p, err := tx.PaiementDe(ctx, paiement)
		if err != nil {
			return err
		}
		if p == nil {
			return errPaiement
		}
		// Verrouille la réservation avant de décider.
		r, _, err := tx.Trouver(ctx, p.Client, p.Reservation)
		if err != nil {
			return err
		}
		fait, err := tx.DeciderPaiement(ctx, paiement, equipe, statut, motif)
		if err != nil {
			return err
		}
		if !fait {
			return errDejaDecide
		}
		if err := tx.Noter(ctx, r.ID, equipe, p.Type+"_"+statut); err != nil {
			return err
		}
		return suite(tx, *r, *p)
	})
}

func lireMotif(motif string) (string, error) {
	motif = strings.TrimSpace(motif)
	if n := len([]rune(motif)); n < 3 || n > motifMax {
		return "", errMotif
	}
	return motif, nil
}
