// Package taux récupère chaque jour le taux indicatif de la BCC et le contrôle.
package taux

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/taux"
	"github.com/kgermando/kolhome-api/utils"
)

// Écart maximal accepté avec le dernier taux valide, en pour cent.
const ecartMaxPct = 5

type Service struct{ depot *depot.Repository }

func New(d *depot.Repository) *Service { return &Service{depot: d} }

// Actuel renvoie nil tant qu'aucun taux n'est connu : le site n'affiche alors que des dollars.
func (s *Service) Actuel(ctx context.Context) (*models.Taux, error) { return s.depot.Actuel(ctx) }

// Actualiser ne fait rien si le taux du jour est déjà enregistré. En cas d'échec, le dernier taux valide reste.
func (s *Service) Actualiser(ctx context.Context) error {
	fait, err := s.depot.DejaRecupere(ctx, utils.Aujourdhui(time.Now()).Format(utils.FormatJour))
	if err != nil || fait {
		return err
	}
	nouveau, err := telecharger(ctx)
	if err != nil {
		return fmt.Errorf("taux BCC : %w", err)
	}
	ancien, err := s.depot.Actuel(ctx)
	if err != nil {
		return err
	}
	suspect := anormal(ancien, nouveau)
	ajoute, err := s.depot.Ajouter(ctx, nouveau, suspect)
	if err != nil || !ajoute {
		return err
	}
	if suspect {
		slog.Warn("taux BCC anormal : à valider par l'équipe", "jour", nouveau.Jour, "vendeur_e4", nouveau.VendeurE4)
		return nil
	}
	slog.Info("taux BCC enregistré", "jour", nouveau.Jour, "vendeur_e4", nouveau.VendeurE4)
	return nil
}

func anormal(ancien *models.Taux, nouveau models.Taux) bool {
	if ancien == nil {
		return false
	}
	ecart := nouveau.VendeurE4 - ancien.VendeurE4
	return max(ecart, -ecart)*100 > ancien.VendeurE4*ecartMaxPct
}
