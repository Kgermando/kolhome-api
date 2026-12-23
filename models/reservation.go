package models

import (
	"time"

	"github.com/google/uuid"
)

type StatutReservation string

const (
	AttenteAcompte   StatutReservation = "attente_acompte"
	AcompteAVerifier StatutReservation = "acompte_a_verifier"
	Confirmee        StatutReservation = "confirmee"
	Annulee          StatutReservation = "annulee"
	Expiree          StatutReservation = "expiree"
	Rejetee          StatutReservation = "rejetee"
)

// Periode couvre les nuits de Debut inclus à Fin exclu (AAAA-MM-JJ).
type Periode struct {
	Debut string `json:"debut"`
	Fin   string `json:"fin"`
}

// Montant est toujours connu en dollars ; en francs seulement si un taux BCC existait.
type Montant struct {
	Cents int64  `json:"cents"`
	CDF   *int64 `json:"cdf"`
}

type Devis struct {
	Nuits         int     `json:"nuits"`
	PrixNuitCents int64   `json:"prixNuitCents"`
	Total         Montant `json:"total"`
	Acompte       Montant `json:"acompte"`
	Solde         Montant `json:"solde"`
	SoldeAvant    string  `json:"soldeAvant"`
	JourTaux      *string `json:"jourTaux"`
}

type LogementReserve struct {
	Slug     string `json:"slug"`
	Nom      string `json:"nom"`
	Quartier string `json:"quartier"`
}

type Reservation struct {
	ID         uuid.UUID         `json:"id"`
	Reference  string            `json:"reference"`
	Statut     StatutReservation `json:"statut"`
	Logement   LogementReserve   `json:"logement"`
	Arrivee    string            `json:"arrivee"`
	Depart     string            `json:"depart"`
	Personnes  int               `json:"personnes"`
	Total      Montant           `json:"total"`
	Acompte    Montant           `json:"acompte"`
	SoldeAvant string            `json:"soldeAvant"`
	JourTaux   *string           `json:"jourTaux"`
	ExpireLe   time.Time         `json:"expireLe"`
	CreeLe     time.Time         `json:"creeLe"`
}

func (r Reservation) Solde() Montant {
	m := Montant{Cents: r.Total.Cents - r.Acompte.Cents}
	if r.Total.CDF != nil && r.Acompte.CDF != nil {
		cdf := *r.Total.CDF - *r.Acompte.CDF
		m.CDF = &cdf
	}
	return m
}

type Paiement struct {
	Type       string    `json:"type"`
	Operateur  string    `json:"operateur"`
	Reference  string    `json:"reference"`
	Devise     string    `json:"devise"`
	Montant    Montant   `json:"montant"`
	Statut     string    `json:"statut"`
	MotifRejet *string   `json:"motifRejet"`
	DeclareLe  time.Time `json:"declareLe"`
}

type APayer struct {
	Type    string  `json:"type"`
	Montant Montant `json:"montant"`
}

type Annulation struct {
	Possible           bool  `json:"possible"`
	RemboursementCents int64 `json:"remboursementCents"`
}

// Remboursement dû au client : « a_faire », puis « fait » quand l'équipe a renvoyé l'argent.
type Remboursement struct {
	MontantCents int64  `json:"montantCents"`
	Statut       string `json:"statut"`
}

type ReservationDetail struct {
	Reservation
	Solde          Montant         `json:"solde"`
	Paiements      []Paiement      `json:"paiements"`
	APayer         *APayer         `json:"aPayer"`
	Annulation     Annulation      `json:"annulation"`
	Remboursements []Remboursement `json:"remboursements"`
}
