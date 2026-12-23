package annonce

import (
	"context"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/annonce"
)

const parPage = 20

// Lister renvoie une page d'annonces avec le nombre total de pages.
func (s *Service) Lister(ctx context.Context, a Auteur, statut string, page int) (models.ListeAnnonces, error) {
	filtre := depot.Filtre{Proprietaire: a.filtre(), Statut: statut, Limite: parPage, Decalage: (page - 1) * parPage}
	total, err := s.depot.Compter(ctx, filtre)
	if err != nil {
		return models.ListeAnnonces{}, err
	}
	annonces, err := s.depot.Lister(ctx, filtre)
	if err != nil {
		return models.ListeAnnonces{}, err
	}
	return models.ListeAnnonces{Annonces: annonces, Total: total, Page: page, Pages: nombrePages(total)}, nil
}

func nombrePages(total int) int {
	return max(1, (total+parPage-1)/parPage)
}
