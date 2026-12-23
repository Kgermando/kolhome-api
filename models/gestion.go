package models

import (
	"time"

	"github.com/google/uuid"
)

// PaiementAVerifier est une référence donnée par un client, à comparer avec le compte marchand.
type PaiementAVerifier struct {
	ID            uuid.UUID         `json:"id"`
	ReservationID uuid.UUID         `json:"reservationId"`
	Reservation   string            `json:"reservation"`
	Statut        StatutReservation `json:"statutReservation"`
	Logement      string            `json:"logement"`
	Arrivee       string            `json:"arrivee"`
	Client        Personne          `json:"client"`
	Paiement
}

type RemboursementAFaire struct {
	ID            uuid.UUID `json:"id"`
	ReservationID uuid.UUID `json:"reservationId"`
	Reservation   string    `json:"reservation"`
	Client        Personne  `json:"client"`
	MontantCents  int64     `json:"montantCents"`
	Motif         string    `json:"motif"`
	CreeLe        time.Time `json:"creeLe"`
}

// ReservationEquipe est une ligne de la liste de l'équipe.
type ReservationEquipe struct {
	Reservation
	Client                Personne `json:"client"`
	Proprietaire          Personne `json:"proprietaire"`
	CommissionCents       int64    `json:"commissionCents"`
	PartProprietaireCents int64    `json:"partProprietaireCents"`
	Reversee              bool     `json:"reversee"`
}

type ReservationEquipeDetail struct {
	ReservationEquipe
	Paiements      []Paiement      `json:"paiements"`
	Remboursements []Remboursement `json:"remboursements"`
	Annulable      bool            `json:"annulable"`
}

// ReservationProprietaire ne donne pas le téléphone du client : la mise en relation passe par KolHome.
type ReservationProprietaire struct {
	ID                    uuid.UUID         `json:"id"`
	Reference             string            `json:"reference"`
	Statut                StatutReservation `json:"statut"`
	Logement              string            `json:"logement"`
	Client                string            `json:"client"`
	Arrivee               string            `json:"arrivee"`
	Depart                string            `json:"depart"`
	Personnes             int               `json:"personnes"`
	TotalCents            int64             `json:"totalCents"`
	CommissionCents       int64             `json:"commissionCents"`
	PartProprietaireCents int64             `json:"partProprietaireCents"`
	Reversee              bool              `json:"reversee"`
}

// DateBloquee est une période prise, par un client ou par le propriétaire.
type DateBloquee struct {
	ID     uuid.UUID `json:"id"`
	Debut  string    `json:"debut"`
	Fin    string    `json:"fin"`
	Client bool      `json:"client"`
}

type AReverser struct {
	Proprietaire Personne `json:"proprietaire"`
	Reservations int      `json:"reservations"`
	MontantCents int64    `json:"montantCents"`
}

type Reversement struct {
	ID           uuid.UUID `json:"id"`
	Proprietaire string    `json:"proprietaire"`
	MontantCents int64     `json:"montantCents"`
	Operateur    string    `json:"operateur"`
	Reference    string    `json:"reference"`
	Reservations int       `json:"reservations"`
	CreeLe       time.Time `json:"creeLe"`
}

type TauxHistorique struct {
	ID        uuid.UUID `json:"id"`
	Jour      string    `json:"jour"`
	VendeurE4 int64     `json:"cdfParUsdE4"`
	Source    string    `json:"source"`
	Statut    string    `json:"statut"`
	Auteur    *string   `json:"auteur"`
	CreeLe    time.Time `json:"creeLe"`
}

type OperateurReglage struct {
	Code        string  `json:"code"`
	Nom         string  `json:"nom"`
	Numero      *string `json:"numero"`
	NomMarchand *string `json:"nomMarchand"`
}

// Releve : un versement et les réservations qu'il paie.
type Releve struct {
	Proprietaire Personne
	MontantCents int64
	Operateur    string
	Reference    string
	Le           time.Time
	Sejours      []SejourReverse
}

type SejourReverse struct {
	Reference       string
	Logement        string
	Arrivee, Depart string
	Statut          StatutReservation
	CommissionCents int64
	PartCents       int64
}
