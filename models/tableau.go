package models

import "github.com/google/uuid"

// TableauAdmin liste d'abord ce qui attend une action de l'équipe.
type TableauAdmin struct {
	PaiementsAVerifier   int       `json:"paiementsAVerifier"`
	RemboursementsAFaire int       `json:"remboursementsAFaire"`
	AnnoncesAVerifier    int       `json:"annoncesAVerifier"`
	SoldesEnRetard       int       `json:"soldesEnRetard"`
	TauxSuspects         int       `json:"tauxSuspects"`
	ProprietairesAPayer  int       `json:"proprietairesAPayer"`
	LogementsPublies     int       `json:"logementsPublies"`
	SejoursMois          int       `json:"sejoursMois"`
	EncaisseMoisCents    int64     `json:"encaisseMoisCents"`
	CommissionMoisCents  int64     `json:"commissionMoisCents"`
	Arrivees             []Arrivee `json:"arrivees"`
}

// Arrivee est attendue aujourd'hui ou demain.
type Arrivee struct {
	ReservationID uuid.UUID `json:"reservationId"`
	Arrivee       string    `json:"arrivee"`
	Logement      string    `json:"logement"`
	Client        string    `json:"client"`
	Telephone     string    `json:"telephone"`
	Personnes     int       `json:"personnes"`
}

type TableauProprietaire struct {
	ARecevoirCents    int64 `json:"aRecevoirCents"`
	RecuCents         int64 `json:"recuCents"`
	SejoursAVenir     int   `json:"sejoursAVenir"`
	LogementsPublies  int   `json:"logementsPublies"`
	AnnoncesACorriger int   `json:"annoncesACorriger"`
}
