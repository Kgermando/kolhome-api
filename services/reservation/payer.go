package reservation

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
)

// Une référence saisie après l'expiration est encore acceptée pendant ce délai : l'argent est peut-être déjà parti.
const delaiReferenceTardive = 7 * 24 * time.Hour

var formatReference = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.\-]{4,39}$`)

type Declaration struct {
	Operateur string `json:"operateur"`
	Reference string `json:"reference"`
	Devise    string `json:"devise"`
}

// aPayer renvoie ce que le client doit régler maintenant, ou nil.
func aPayer(r models.Reservation, paiements []models.Paiement, maintenant time.Time) *models.APayer {
	actif := func(genre string) bool {
		return slices.ContainsFunc(paiements, func(p models.Paiement) bool { return p.Type == genre && p.Statut != "rejete" })
	}
	switch r.Statut {
	case models.AttenteAcompte:
		return &models.APayer{Type: "acompte", Montant: r.Acompte}
	case models.Expiree:
		if !actif("acompte") && maintenant.Before(r.ExpireLe.Add(delaiReferenceTardive)) {
			return &models.APayer{Type: "acompte", Montant: r.Acompte}
		}
	case models.Confirmee:
		if solde := r.Solde(); solde.Cents > 0 && !actif("solde") {
			return &models.APayer{Type: "solde", Montant: solde}
		}
	}
	return nil
}

// DeclarerPaiement enregistre la référence donnée par le client. L'équipe la vérifie ensuite.
func (s *Service) DeclarerPaiement(ctx context.Context, langue models.Langue, client, id uuid.UUID, d Declaration) (*models.ReservationDetail, error) {
	reference := strings.ToUpper(strings.Join(strings.Fields(d.Reference), ""))
	if !formatReference.MatchString(reference) {
		return nil, models.Invalide("reference_invalide", "Cette référence de transaction est incorrecte.")
	}
	operateurs, err := s.reglages.Operateurs(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(operateurs, func(o models.Operateur) bool { return o.Code == d.Operateur }) {
		return nil, models.Invalide("operateur_inconnu", "Choisissez l'opérateur utilisé pour le paiement.")
	}

	err = s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		r, paiements, err := tx.Trouver(ctx, client, id)
		if err != nil {
			return err
		}
		if r == nil {
			return errReservation
		}
		du := aPayer(*r, paiements, s.maintenant())
		if du == nil {
			return models.Conflit("rien_a_payer", "Aucun paiement n'est attendu pour cette réservation.")
		}
		p := models.Paiement{Type: du.Type, Operateur: d.Operateur, Reference: reference, Devise: d.Devise, Montant: models.Montant{Cents: du.Montant.Cents}}
		switch {
		case d.Devise == "CDF" && du.Montant.CDF != nil:
			p.Montant.CDF = du.Montant.CDF
		case d.Devise != "USD":
			return models.Invalide("devise_invalide", "Choisissez la monnaie utilisée pour le paiement.")
		}
		if err := tx.DeclarerPaiement(ctx, id, client, p); err != nil {
			return err
		}
		if du.Type == "solde" {
			return nil
		}
		return s.garderLesDates(ctx, tx, *r, client)
	})
	switch {
	case errors.Is(err, depot.ErrReferencePrise):
		return nil, models.Conflit("reference_utilisee", "Cette référence a déjà été utilisée. Vérifiez votre SMS de confirmation.")
	case errors.Is(err, depot.ErrPaiementEnCours):
		return nil, models.Conflit("rien_a_payer", "Un paiement est déjà en cours de vérification.")
	case err != nil:
		return nil, err
	}
	return s.Trouver(ctx, langue, client, id)
}

// garderLesDates bloque les dates jusqu'à la décision de l'équipe. Si la réservation avait expiré et que
// les dates ont été reprises, elle reste expirée : l'équipe verra un paiement à rembourser.
func (s *Service) garderLesDates(ctx context.Context, tx depot.Tx, r models.Reservation, client uuid.UUID) error {
	if r.Statut == models.Expiree {
		logement, err := tx.LogementDe(ctx, r.ID)
		if err != nil {
			return err
		}
		// Libère aussi le blocage dépassé de cette réservation, si la tâche n'est pas encore passée.
		if err := tx.ExpirerLogement(ctx, logement); err != nil {
			return err
		}
		err = tx.OccuperSiLibre(ctx, logement, r.ID, models.Periode{Debut: r.Arrivee, Fin: r.Depart})
		if errors.Is(err, depot.ErrDatesPrises) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return tx.ChangerStatut(ctx, r.ID, client, models.AcompteAVerifier)
}
