package recu

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/kgermando/kolhome-api/models"
)

func TestMontants(t *testing.T) {
	cas := map[string]string{
		dollars(123450, models.Francais): "1 234,50 $",
		dollars(5, models.Anglais):       "$0.05",
		francs(185450, models.Francais):  "185 450 FC",
		francs(1185450, models.Swahili):  "1,185,450 FC",
	}
	for obtenu, attendu := range cas {
		if obtenu != attendu {
			t.Errorf("%q, attendu %q", obtenu, attendu)
		}
	}
}

func exemple() models.ReservationDetail {
	cdf := int64(371_000)
	jourTaux := "2026-12-22"
	return models.ReservationDetail{
		Reservation: models.Reservation{
			Reference: "KH-ABC1234", Statut: models.Confirmee,
			Logement: models.LogementReserve{Nom: "Appartement près du marché", Quartier: "Golf"},
			Arrivee:  "2027-02-01", Depart: "2027-02-04", Personnes: 2, SoldeAvant: "2027-01-31",
			Total: models.Montant{Cents: 160_00, CDF: &cdf}, Acompte: models.Montant{Cents: 80_00}, JourTaux: &jourTaux,
		},
		Solde: models.Montant{Cents: 80_00},
		Paiements: []models.Paiement{
			{Type: "acompte", Operateur: "mpesa", Reference: "ABC12345", Devise: "USD", Montant: models.Montant{Cents: 80_00}, Statut: "confirme", DeclareLe: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)},
			{Type: "solde", Operateur: "airtel", Reference: "XYZ99999", Devise: "USD", Montant: models.Montant{Cents: 80_00}, Statut: "a_verifier"},
		},
	}
}

func TestPayeeSeulementApresConfirmation(t *testing.T) {
	d := exemple()
	if !Payee(d) {
		t.Fatal("un paiement est confirmé")
	}
	d.Paiements = d.Paiements[1:]
	if Payee(d) {
		t.Fatal("aucun paiement confirmé")
	}
}

func TestDocumentsPDF(t *testing.T) {
	client := models.Utilisateur{Nom: "Client Essai", Telephone: "+243990000000"}
	for _, langue := range []models.Langue{models.Francais, models.Anglais, models.Swahili} {
		pdf, err := Reservation(exemple(), client, langue, time.Now())
		if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
			t.Fatalf("%s : %v", langue, err)
		}
		if dossier := os.Getenv("RECU_DOSSIER"); dossier != "" {
			os.WriteFile(dossier+"/recu-"+string(langue)+".pdf", pdf, 0o644)
		}
	}
	releve := models.Releve{
		Proprietaire: models.Personne{Nom: "Mama Propriétaire", Telephone: "+243990000001"},
		MontantCents: 170_40, Operateur: "orange", Reference: "VERS12345", Le: time.Now(),
		Sejours: []models.SejourReverse{
			{Reference: "KH-ABC1234", Logement: "Appartement Golf", Arrivee: "2027-02-01", Depart: "2027-02-04", Statut: models.Confirmee, CommissionCents: 24_00, PartCents: 136_00},
			{Reference: "KH-DEF5678", Logement: "Appartement Golf", Arrivee: "2027-02-10", Depart: "2027-02-12", Statut: models.Annulee, CommissionCents: 6_00, PartCents: 34_00},
		},
	}
	pdf, err := Releve(releve, time.Now())
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatal(err)
	}
	if dossier := os.Getenv("RECU_DOSSIER"); dossier != "" {
		os.WriteFile(dossier+"/releve.pdf", pdf, 0o644)
	}
}
