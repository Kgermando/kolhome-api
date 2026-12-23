// Package reservation porte les règles de réservation : dates, prix, paiement et annulation.
package reservation

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	reglage "github.com/kgermando/kolhome-api/repository/reglage"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
	"github.com/kgermando/kolhome-api/services/taux"
)

type Service struct {
	depot    *depot.Repository
	reglages *reglage.Repository
	taux     *taux.Service
	// avecExemples permet de réserver les annonces d'exemple (démonstration locale).
	avecExemples bool
	maintenant   func() time.Time
}

func New(d *depot.Repository, r *reglage.Repository, t *taux.Service, avecExemples bool) *Service {
	return &Service{depot: d, reglages: r, taux: t, avecExemples: avecExemples, maintenant: time.Now}
}

var errLogement = models.Introuvable("logement_introuvable", "Ce logement n'est pas disponible à la réservation.")
var errReservation = models.Introuvable("reservation_introuvable", "Cette réservation n'existe pas.")

// Expirer libère les dates des réservations non payées à temps.
func (s *Service) Expirer(ctx context.Context) error {
	n, err := s.depot.Expirer(ctx)
	if n > 0 {
		slog.Info("réservations expirées", "nombre", n)
	}
	return err
}

func (s *Service) Lister(ctx context.Context, langue models.Langue, client uuid.UUID) ([]models.Reservation, error) {
	return s.depot.DuClient(ctx, langue, client)
}

func (s *Service) Trouver(ctx context.Context, langue models.Langue, client, id uuid.UUID) (*models.ReservationDetail, error) {
	r, paiements, err := s.depot.Trouver(ctx, langue, client, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errReservation
	}
	reglages, err := s.reglages.Lire(ctx)
	if err != nil {
		return nil, err
	}
	remboursements, err := s.depot.Remboursements(ctx, id)
	if err != nil {
		return nil, err
	}
	return &models.ReservationDetail{
		Reservation: *r, Solde: r.Solde(), Paiements: paiements,
		APayer: aPayer(*r, paiements, s.maintenant()), Annulation: annulation(*r, paiements, reglages, s.maintenant()),
		Remboursements: remboursements,
	}, nil
}
