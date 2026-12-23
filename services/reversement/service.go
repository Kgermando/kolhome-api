// Package reversement porte les règles des versements aux propriétaires.
package reversement

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reversement"
	"github.com/kgermando/kolhome-api/services/recu"
)

var formatReference = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.\-]{4,39}$`)

type Service struct{ depot *depot.Repository }

func New(d *depot.Repository) *Service { return &Service{depot: d} }

func (s *Service) AFaire(ctx context.Context) ([]models.AReverser, error) { return s.depot.AFaire(ctx) }

func (s *Service) Lister(ctx context.Context, proprietaire *uuid.UUID) ([]models.Reversement, error) {
	return s.depot.Lister(ctx, proprietaire)
}

var errVersement = models.Introuvable("versement_introuvable", "Ce versement n'existe pas.")

// Releve : le PDF d'un versement. proprietaire nil : l'équipe, qui voit tous les versements.
func (s *Service) Releve(ctx context.Context, id uuid.UUID, proprietaire *uuid.UUID) ([]byte, error) {
	r, err := s.depot.Releve(ctx, id, proprietaire)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errVersement
	}
	return recu.Releve(*r, time.Now())
}

type Versement struct {
	Proprietaire uuid.UUID `json:"proprietaire"`
	MontantCents int64     `json:"montantCents"`
	Operateur    string    `json:"operateur"`
	Reference    string    `json:"reference"`
}

// Enregistrer note un versement que l'équipe a déjà envoyé par mobile money.
func (s *Service) Enregistrer(ctx context.Context, equipe uuid.UUID, v Versement) error {
	reference := strings.ToUpper(strings.Join(strings.Fields(v.Reference), ""))
	if !formatReference.MatchString(reference) {
		return models.Invalide("reference_invalide", "Cette référence de transaction est incorrecte.")
	}
	switch v.Operateur {
	case "mpesa", "airtel", "orange":
	default:
		return models.Invalide("operateur_inconnu", "Choisissez l'opérateur utilisé.")
	}
	err := s.depot.Creer(ctx, depot.Nouveau{Proprietaire: v.Proprietaire, Auteur: equipe, AttenduCents: v.MontantCents, Operateur: v.Operateur, Reference: reference})
	switch {
	case errors.Is(err, depot.ErrReferencePrise):
		return models.Conflit("reference_utilisee", "Cette référence a déjà été utilisée.")
	case errors.Is(err, depot.ErrMontantChange):
		return models.Conflit("montant_change", "Le montant à verser a changé. Rechargez la page avant d'enregistrer.")
	}
	return err
}
