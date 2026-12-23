// Package quartier porte les règles métier des quartiers.
package quartier

import (
	"context"
	"fmt"

	"github.com/kgermando/kolhome-api/models"
)

type depot interface {
	Lister(ctx context.Context, langue models.Langue) ([]models.Quartier, error)
}

type Service struct{ depot depot }

func New(d depot) *Service { return &Service{depot: d} }

func (s *Service) Lister(ctx context.Context, langue models.Langue) ([]models.Quartier, error) {
	quartiers, err := s.depot.Lister(ctx, langue)
	if err != nil {
		return nil, fmt.Errorf("lecture des quartiers : %w", err)
	}
	return quartiers, nil
}
