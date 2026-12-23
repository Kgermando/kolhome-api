package reservation

import (
	"context"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// Devis calcule le prix d'un séjour sans rien réserver.
func (s *Service) Devis(ctx context.Context, slug string, p models.Periode) (*models.Devis, error) {
	sejour, err := lireSejour(p, utils.Aujourdhui(s.maintenant()))
	if err != nil {
		return nil, err
	}
	offre, err := s.depot.Offre(ctx, slug, s.avecExemples)
	if err != nil {
		return nil, err
	}
	if offre == nil {
		return nil, errLogement
	}
	reglages, err := s.reglages.Lire(ctx)
	if err != nil {
		return nil, err
	}
	taux, err := s.taux.Actuel(ctx)
	if err != nil {
		return nil, err
	}
	t := calculer(sejour, offre.PrixNuitCents, offre.CommissionBps, reglages, taux)
	d := &models.Devis{
		Nuits: sejour.nuits, PrixNuitCents: offre.PrixNuitCents, Total: t.Total, Acompte: t.Acompte, Solde: t.Solde,
		SoldeAvant: sejour.soldeAvant.Format(utils.FormatJour),
	}
	if taux != nil {
		d.JourTaux = &taux.Jour
	}
	return d, nil
}

// DatesPrises renvoie les nuits indisponibles, d'aujourd'hui à la fin de la période réservable.
func (s *Service) DatesPrises(ctx context.Context, slug string) ([]models.Periode, error) {
	offre, err := s.depot.Offre(ctx, slug, s.avecExemples)
	if err != nil {
		return nil, err
	}
	if offre == nil {
		return nil, errLogement
	}
	debut := utils.Aujourdhui(s.maintenant())
	return s.depot.DatesPrises(ctx, offre.ID, models.Periode{
		Debut: debut.Format(utils.FormatJour), Fin: debut.AddDate(0, 0, horizonJours+nuitsMax).Format(utils.FormatJour),
	})
}
