package reservation

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
	"github.com/kgermando/kolhome-api/utils"
)

func (s *Service) DuProprietaire(ctx context.Context, proprietaire uuid.UUID) ([]models.ReservationProprietaire, error) {
	return s.depot.DuProprietaire(ctx, proprietaire)
}

func (s *Service) Dates(ctx context.Context, proprietaire, logement uuid.UUID) ([]models.DateBloquee, error) {
	return s.surLogement(ctx, proprietaire, logement, func(depot.Tx) error { return nil })
}

// Bloquer retire des dates de la vente : le propriétaire occupe le logement, ou des travaux sont prévus.
func (s *Service) Bloquer(ctx context.Context, proprietaire, logement uuid.UUID, p models.Periode) ([]models.DateBloquee, error) {
	if _, err := lireSejour(p, utils.Aujourdhui(s.maintenant())); err != nil {
		return nil, err
	}
	dates, err := s.surLogement(ctx, proprietaire, logement, func(tx depot.Tx) error {
		if err := tx.ExpirerLogement(ctx, logement); err != nil {
			return err
		}
		return tx.Bloquer(ctx, logement, p)
	})
	if errors.Is(err, depot.ErrDatesPrises) {
		return nil, models.Conflit("dates_prises", "Une partie de ces dates est déjà prise.")
	}
	return dates, err
}

func (s *Service) Debloquer(ctx context.Context, proprietaire, logement, date uuid.UUID) ([]models.DateBloquee, error) {
	return s.surLogement(ctx, proprietaire, logement, func(tx depot.Tx) error { return tx.Debloquer(ctx, logement, date) })
}

func (s *Service) surLogement(ctx context.Context, proprietaire, logement uuid.UUID, faire func(depot.Tx) error) (dates []models.DateBloquee, err error) {
	err = s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		ok, err := tx.AppartientA(ctx, logement, proprietaire)
		if err != nil {
			return err
		}
		if !ok {
			return errLogement
		}
		if err := faire(tx); err != nil {
			return err
		}
		dates, err = tx.Dates(ctx, logement)
		return err
	})
	return dates, err
}
