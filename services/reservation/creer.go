package reservation

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depot "github.com/kgermando/kolhome-api/repository/reservation"
	"github.com/kgermando/kolhome-api/utils"
)

// Au-delà, un seul client pourrait bloquer beaucoup de dates sans payer.
const enAttenteMax = 2

type Demande struct {
	Logement  string `json:"logement"`
	Arrivee   string `json:"arrivee"`
	Depart    string `json:"depart"`
	Personnes int    `json:"personnes"`
}

// Creer bloque les dates et fige les montants, calculés ici et jamais repris du téléphone.
func (s *Service) Creer(ctx context.Context, langue models.Langue, client uuid.UUID, d Demande) (*models.ReservationDetail, error) {
	sejour, err := lireSejour(models.Periode{Debut: d.Arrivee, Fin: d.Depart}, utils.Aujourdhui(s.maintenant()))
	if err != nil {
		return nil, err
	}
	reglages, err := s.reglages.Lire(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.paiementPossible(ctx); err != nil {
		return nil, err
	}
	taux, err := s.taux.Actuel(ctx)
	if err != nil {
		return nil, err
	}

	var id uuid.UUID
	err = s.depot.Ensemble(ctx, func(tx depot.Tx) error {
		enAttente, err := tx.EnAttente(ctx, client)
		if err != nil {
			return err
		}
		if enAttente >= enAttenteMax {
			return models.Conflit("trop_en_attente", "Vous avez déjà 2 réservations à payer. Payez-les ou annulez-les d'abord.")
		}
		offre, err := tx.Offre(ctx, d.Logement, s.avecExemples)
		if err != nil {
			return err
		}
		if offre == nil {
			return errLogement
		}
		if d.Personnes < 1 || d.Personnes > offre.Capacite {
			return models.Invalide("trop_de_personnes", "Ce logement ne peut pas accueillir ce nombre de personnes.")
		}
		if err := tx.ExpirerLogement(ctx, offre.ID); err != nil {
			return err
		}
		t := calculer(sejour, offre.PrixNuitCents, offre.CommissionBps, reglages, taux)
		n := depot.Nouvelle{
			Reference: nouvelleReference(), Logement: offre.ID, Client: client,
			Arrivee: d.Arrivee, Depart: d.Depart, SoldeAvant: sejour.soldeAvant.Format(utils.FormatJour),
			Personnes: d.Personnes, CommissionBps: offre.CommissionBps, BlocageMinutes: reglages.BlocageMinutes,
			PrixNuitCents: offre.PrixNuitCents, TotalCents: t.Total.Cents, AcompteCents: t.Acompte.Cents,
			CommissionCents: t.CommissionCents, PartProprietaireCents: t.PartProprietaire,
			TotalCDF: t.Total.CDF, AcompteCDF: t.Acompte.CDF,
		}
		if taux != nil {
			n.Taux = &taux.ID
		}
		if id, err = tx.Creer(ctx, n); err != nil {
			return err
		}
		return tx.Occuper(ctx, offre.ID, id, models.Periode{Debut: d.Arrivee, Fin: d.Depart})
	})
	if errors.Is(err, depot.ErrDatesPrises) {
		return nil, models.Conflit("dates_prises", "Ces dates viennent d'être prises. Choisissez d'autres dates.")
	}
	if err != nil {
		return nil, err
	}
	return s.Trouver(ctx, langue, client, id)
}

// paiementPossible évite de bloquer des dates que personne ne pourrait payer.
func (s *Service) paiementPossible(ctx context.Context) error {
	operateurs, err := s.reglages.Operateurs(ctx)
	if err == nil && len(operateurs) == 0 {
		return models.ErreurMetier{Statut: http.StatusServiceUnavailable, Code: "paiement_indisponible", Message: "Le paiement n'est pas encore ouvert. Réessayez plus tard."}
	}
	return err
}

// Sans 0, O, 1, I ni L : le client peut la lire au téléphone.
const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func nouvelleReference() string {
	octets := make([]byte, 7)
	rand.Read(octets)
	for i, o := range octets {
		octets[i] = alphabet[int(o)%len(alphabet)]
	}
	return "KH-" + string(octets)
}
