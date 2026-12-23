package reservation

import (
	"context"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/services/recu"
)

// Recu : PDF de la réservation du client connecté, une fois un paiement confirmé.
func (s *Service) Recu(ctx context.Context, langue models.Langue, client models.Utilisateur, id uuid.UUID) ([]byte, error) {
	d, err := s.Trouver(ctx, langue, client.ID, id)
	if err != nil {
		return nil, err
	}
	if !recu.Payee(*d) {
		return nil, models.Conflit("recu_indisponible", "Le reçu sera disponible quand KolHome aura confirmé un paiement.")
	}
	return recu.Reservation(*d, client, langue, s.maintenant())
}
