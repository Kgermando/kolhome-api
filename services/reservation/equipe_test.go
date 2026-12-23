package reservation

import (
	"testing"

	"github.com/google/uuid"

	"github.com/kgermando/kolhome-api/models"
	depotreversement "github.com/kgermando/kolhome-api/repository/reversement"
	"github.com/kgermando/kolhome-api/services/reversement"
)

func paiementEnAttente(t *testing.T, s *Service) uuid.UUID {
	t.Helper()
	liste, err := s.PaiementsAVerifier(t.Context())
	if err != nil || len(liste) != 1 {
		t.Fatalf("%+v, %v", liste, err)
	}
	return liste[0].ID
}

func TestConfirmerRejeterEtVerser(t *testing.T) {
	s, db, c := preparer(t, 2)
	equipe := c[1]
	statut := func(r *models.ReservationDetail) models.StatutReservation {
		r, err := s.Trouver(t.Context(), models.Francais, c[0], r.ID)
		if err != nil {
			t.Fatal(err)
		}
		return r.Statut
	}
	declarer := func(r *models.ReservationDetail, ref string) {
		if _, err := s.DeclarerPaiement(t.Context(), models.Francais, c[0], r.ID, Declaration{Operateur: "mpesa", Reference: ref, Devise: "USD"}); err != nil {
			t.Fatal(err)
		}
	}

	// Rejet : les dates sont libérées et le client lit le motif.
	r, err := s.Creer(t.Context(), models.Francais, c[0], demande(-1, 1))
	if code(err) != "date_passee" {
		t.Fatalf("date passée acceptée : %v", err)
	}
	r, _ = s.Creer(t.Context(), models.Francais, c[0], demande(0, 2))
	declarer(r, "FAUX12345")
	p := paiementEnAttente(t, s)
	if err := s.RejeterPaiement(t.Context(), equipe, p, ""); code(err) != "motif_requis" {
		t.Fatalf("rejet sans motif : %v", err)
	}
	if err := s.RejeterPaiement(t.Context(), equipe, p, "Aucun paiement reçu"); err != nil || statut(r) != models.Rejetee {
		t.Fatal(err)
	}
	if err := s.ConfirmerPaiement(t.Context(), equipe, p); code(err) != "deja_decide" {
		t.Fatalf("décidé deux fois : %v", err)
	}

	// Confirmation : arrivée aujourd'hui, tout est payé d'un coup.
	r, err = s.Creer(t.Context(), models.Francais, c[0], demande(0, 2))
	if err != nil {
		t.Fatal(err)
	}
	declarer(r, "BON12345")
	if err := s.ConfirmerPaiement(t.Context(), equipe, paiementEnAttente(t, s)); err != nil || statut(r) != models.Confirmee {
		t.Fatal(err)
	}

	// Versement : une seule fois, et pour le montant affiché.
	v := reversement.New(depotreversement.New(db))
	dus, err := v.AFaire(t.Context())
	if err != nil || len(dus) != 1 || dus[0].MontantCents != 136_00 {
		t.Fatalf("%+v, %v", dus, err)
	}
	versement := reversement.Versement{Proprietaire: dus[0].Proprietaire.ID, MontantCents: 100, Operateur: "airtel", Reference: "VERS12345"}
	if err := v.Enregistrer(t.Context(), equipe, versement); code(err) != "montant_change" {
		t.Fatalf("mauvais montant accepté : %v", err)
	}
	versement.MontantCents = dus[0].MontantCents
	if err := v.Enregistrer(t.Context(), equipe, versement); err != nil {
		t.Fatal(err)
	}
	if err := v.Enregistrer(t.Context(), equipe, versement); code(err) != "montant_change" {
		t.Fatalf("versé deux fois : %v", err)
	}
	// Après le versement, l'équipe ne peut plus annuler.
	if err := s.AnnulerPourLeClient(t.Context(), equipe, r.ID); code(err) != "annulation_impossible" {
		t.Fatalf("annulation après versement : %v", err)
	}
}

func TestAnnulationParKolHomeRembourseTout(t *testing.T) {
	s, _, c := preparer(t, 2)
	r, err := s.Creer(t.Context(), models.Francais, c[0], demande(3, 5))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeclarerPaiement(t.Context(), models.Francais, c[0], r.ID, Declaration{Operateur: "mpesa", Reference: "ACPT12345", Devise: "USD"}); err != nil {
		t.Fatal(err)
	}
	if err := s.AnnulerPourLeClient(t.Context(), c[1], r.ID); code(err) != "annulation_impossible" {
		t.Fatalf("annulé pendant la vérification : %v", err)
	}
	if err := s.ConfirmerPaiement(t.Context(), c[1], paiementEnAttente(t, s)); err != nil {
		t.Fatal(err)
	}
	if err := s.AnnulerPourLeClient(t.Context(), c[1], r.ID); err != nil {
		t.Fatal(err)
	}
	a, err := s.RemboursementsAFaire(t.Context())
	if err != nil || len(a) != 1 || a[0].MontantCents != 80_00 || a[0].Motif != "annulation_kolhome" {
		t.Fatalf("%+v, %v", a, err)
	}
	if err := s.MarquerRembourse(t.Context(), c[1], a[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.MarquerRembourse(t.Context(), c[1], a[0].ID); code(err) != "deja_fait" {
		t.Fatal(err)
	}
}

// Annulation tardive par le client : ce que KolHome garde est partagé au taux de commission de la réservation.
func TestAnnulationTardivePartagee(t *testing.T) {
	s, db, c := preparer(t, 2)
	r, err := s.Creer(t.Context(), models.Francais, c[0], demande(3, 5))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeclarerPaiement(t.Context(), models.Francais, c[0], r.ID, Declaration{Operateur: "mpesa", Reference: "TARD12345", Devise: "USD"}); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmerPaiement(t.Context(), c[1], paiementEnAttente(t, s)); err != nil {
		t.Fatal(err)
	}
	// 3 jours avant l'arrivée : 50 % des 80 $ payés sont remboursés, 40 $ sont gardés.
	if _, err := s.Annuler(t.Context(), models.Francais, c[0], r.ID); err != nil {
		t.Fatal(err)
	}
	v := reversement.New(depotreversement.New(db))
	if dus, err := v.AFaire(t.Context()); err != nil || len(dus) != 0 {
		t.Fatalf("versé avant la date d'arrivée : %+v, %v", dus, err)
	}
	executer(t, db, `UPDATE reservations SET arrivee = arrivee - 4, depart = depart - 4, solde_avant = solde_avant - 4`)
	dus, err := v.AFaire(t.Context())
	// 40 $ gardés, 15 % de commission : 6 $ pour KolHome, 34 $ pour le propriétaire.
	if err != nil || len(dus) != 1 || dus[0].MontantCents != 34_00 {
		t.Fatalf("%+v, %v", dus, err)
	}
	liste, err := s.DuProprietaire(t.Context(), dus[0].Proprietaire.ID)
	if err != nil || len(liste) != 1 || liste[0].PartProprietaireCents != 34_00 || liste[0].CommissionCents != 6_00 {
		t.Fatalf("%+v, %v", liste, err)
	}
}
