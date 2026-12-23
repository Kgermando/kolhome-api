// Package reglage contrôle les réglages saisis par l'équipe.
package reglage

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reglage"
	"github.com/kgermando/kolhome-api/utils"
)

var formatNumero = regexp.MustCompile(`^[0-9+*# ]{3,30}$`)

type Service struct{ depot *depot.Repository }

func New(d *depot.Repository) *Service { return &Service{depot: d} }

func (s *Service) Operateurs(ctx context.Context) ([]models.OperateurReglage, error) {
	return s.depot.TousOperateurs(ctx)
}

func (s *Service) Lire(ctx context.Context) (models.Reglages, error) { return s.depot.Lire(ctx) }

// ChangerWhatsApp : un numéro vide cache le bouton du site.
func (s *Service) ChangerWhatsApp(ctx context.Context, equipe uuid.UUID, saisie string) error {
	if strings.TrimSpace(saisie) == "" {
		return s.depot.ChangerWhatsApp(ctx, nil, equipe)
	}
	numero, ok := utils.Telephone(saisie)
	if !ok {
		return models.Invalide("telephone_invalide", "Ce numéro WhatsApp est incorrect.")
	}
	return s.depot.ChangerWhatsApp(ctx, &numero, equipe)
}

// ChangerOperateur : un numéro vide retire cet opérateur du paiement.
func (s *Service) ChangerOperateur(ctx context.Context, code, numero, nom string) error {
	numero, nom = strings.Join(strings.Fields(numero), " "), strings.Join(strings.Fields(nom), " ")
	if numero != "" && !formatNumero.MatchString(numero) {
		return models.Invalide("numero_invalide", "Ce numéro marchand est incorrect.")
	}
	if len([]rune(nom)) > 60 {
		return models.Invalide("nom_invalide", "Ce nom est trop long.")
	}
	return s.depot.ChangerOperateur(ctx, code, ouNul(numero), ouNul(nom))
}

func ouNul(texte string) *string {
	if texte == "" {
		return nil
	}
	return &texte
}
