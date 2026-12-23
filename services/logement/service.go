// Package logement porte les règles du catalogue public.
package logement

import (
	"context"
	"errors"
	"time"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/logement"
)

const (
	parPage = 24
	// Le badge « Nouveau » reste 60 jours après la mise en ligne.
	dureeNouveau = 60 * 24 * time.Hour
)

var (
	ErrIntrouvable = errors.New("logement introuvable")
	ErrRetire      = errors.New("logement retiré")
)

// ErrDeplace signale une ancienne adresse et donne la nouvelle.
type ErrDeplace struct{ Slug string }

func (e ErrDeplace) Error() string { return "logement déplacé vers " + e.Slug }

type Service struct {
	depot *depot.Repository
}

func New(d *depot.Repository) *Service { return &Service{depot: d} }

func (s *Service) Lister(ctx context.Context, langue models.Langue, quartier string, prix models.TranchePrix, page int) (models.ListeLogements, error) {
	filtre := depot.Filtre{Quartier: quartier, Prix: prix, Limite: parPage, Decalage: (page - 1) * parPage}
	total, err := s.depot.Compter(ctx, filtre)
	if err != nil {
		return models.ListeLogements{}, err
	}
	logements, err := s.depot.Lister(ctx, langue, filtre)
	if err != nil {
		return models.ListeLogements{}, err
	}
	for i := range logements {
		logements[i].Nouveau = estNouveau(logements[i].PublieLe)
	}
	pages := max(1, (total+parPage-1)/parPage)
	return models.ListeLogements{Logements: logements, Total: total, Page: page, Pages: pages}, nil
}

func (s *Service) Trouver(ctx context.Context, langue models.Langue, slug string) (*models.LogementDetail, error) {
	l, err := s.depot.Trouver(ctx, langue, slug)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, s.expliquerAbsence(ctx, slug)
	}
	l.Nouveau = estNouveau(l.PublieLe)
	if l.Exemple {
		l.Langues = []models.Langue{}
	}
	return l, nil
}

func (s *Service) expliquerAbsence(ctx context.Context, slug string) error {
	actuel, err := s.depot.SlugActuel(ctx, slug)
	if err != nil {
		return err
	}
	if actuel != "" {
		return ErrDeplace{Slug: actuel}
	}
	retire, err := s.depot.Retire(ctx, slug)
	if err != nil {
		return err
	}
	if retire {
		return ErrRetire
	}
	return ErrIntrouvable
}

func estNouveau(publieLe time.Time) bool { return time.Since(publieLe) < dureeNouveau }
