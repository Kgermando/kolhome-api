package models

import (
	"time"

	"github.com/google/uuid"
)

type QuartierResume struct {
	Slug string `json:"slug"`
	Nom  string `json:"nom"`
}

// LogementResume contient ce qu'affiche une carte de la liste.
type LogementResume struct {
	ID            uuid.UUID      `json:"id"`
	Slug          string         `json:"slug"`
	Type          string         `json:"type"`
	Nom           string         `json:"nom"`
	LangueTexte   Langue         `json:"langueTexte"`
	Quartier      QuartierResume `json:"quartier"`
	Chambres      int            `json:"chambres"`
	Capacite      int            `json:"capacite"`
	PrixNuitCents int64          `json:"prixNuitCents"`
	Verifie       bool           `json:"verifie"`
	Exemple       bool           `json:"exemple"`
	PublieLe      time.Time      `json:"-"`
	Nouveau       bool           `json:"nouveau"`
	// Complet : aucune nuit libre pendant les 30 prochains jours.
	Complet     bool     `json:"complet"`
	Equipements []string `json:"equipements"`
	Photo       *Media   `json:"photo"`
}

// LogementDetail contient ce qu'affiche la fiche publique.
type LogementDetail struct {
	LogementResume
	Description string  `json:"description"`
	Photos      []Media `json:"photos"`
	Video       *Media  `json:"video"`
	// Langues dont le nom et la description sont traduits et relus. Vide pour un exemple.
	Langues []Langue `json:"langues"`
}

type ListeLogements struct {
	Logements []LogementResume `json:"logements"`
	Total     int              `json:"total"`
	Page      int              `json:"page"`
	Pages     int              `json:"pages"`
}
