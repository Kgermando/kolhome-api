package taux

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

func (s *Service) Historique(ctx context.Context) ([]models.TauxHistorique, error) {
	return s.depot.Historique(ctx)
}

// Saisir sert quand le site de la BCC ne répond pas. Un grand écart doit être confirmé.
func (s *Service) Saisir(ctx context.Context, equipe uuid.UUID, vendeurE4 int64, confirme bool) error {
	if vendeurE4 < 100_0000 || vendeurE4 > 100_000_0000 {
		return models.Invalide("taux_invalide", "Ce taux est incorrect. Écrivez le nombre de francs pour 1 dollar.")
	}
	actuel, err := s.depot.Actuel(ctx)
	if err != nil {
		return err
	}
	if !confirme && anormal(actuel, models.Taux{VendeurE4: vendeurE4}) {
		return models.Conflit("taux_ecart", "Ce taux s'écarte de plus de 5 % du dernier. Vérifiez-le, puis confirmez.")
	}
	return s.depot.AjouterManuel(ctx, utils.Aujourdhui(time.Now()).Format(utils.FormatJour), vendeurE4, equipe)
}

func (s *Service) Decider(ctx context.Context, equipe, id uuid.UUID, accepte bool) error {
	fait, err := s.depot.Decider(ctx, id, equipe, accepte)
	if err == nil && !fait {
		return models.Conflit("deja_decide", "Ce taux a déjà été traité.")
	}
	return err
}
