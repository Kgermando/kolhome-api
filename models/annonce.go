package models

import "github.com/google/uuid"

type StatutAnnonce string

const (
	Brouillon StatutAnnonce = "brouillon"
	Soumise   StatutAnnonce = "soumis"
	Publiee   StatutAnnonce = "publie"
	Suspendue StatutAnnonce = "suspendu"
	Archivee  StatutAnnonce = "archive"
)

// Personne est un contact montré à l'équipe.
type Personne struct {
	ID        uuid.UUID `json:"id"`
	Nom       string    `json:"nom"`
	Telephone string    `json:"telephone"`
}

// Annonce est un logement vu par son propriétaire ou par l'équipe, publié ou non.
type Annonce struct {
	ID            uuid.UUID      `json:"id"`
	Slug          string         `json:"slug"`
	Statut        StatutAnnonce  `json:"statut"`
	Type          string         `json:"type"`
	Nom           string         `json:"nom"`
	Description   string         `json:"description"`
	Quartier      QuartierResume `json:"quartier"`
	Chambres      int            `json:"chambres"`
	Capacite      int            `json:"capacite"`
	PrixNuitCents int64          `json:"prixNuitCents"`
	CommissionBps *int           `json:"commissionBps"`
	Verifie       bool           `json:"verifie"`
	Exemple       bool           `json:"exemple"`
	Remarque      *string        `json:"remarque"`
	Proprietaire  Personne       `json:"proprietaire"`
	Equipements   []string       `json:"equipements"`
	Photos        []Media        `json:"photos"`
	// Traductions anglaise et swahilie, saisies par l'équipe. Absentes : le site montre le français.
	Traductions []Traduction `json:"traductions"`
}

// SaisieAnnonce est ce que le propriétaire ou l'équipe remplit.
type SaisieAnnonce struct {
	Type          string   `json:"type"`
	Nom           string   `json:"nom"`
	Description   string   `json:"description"`
	Quartier      string   `json:"quartier"`
	Chambres      int      `json:"chambres"`
	Capacite      int      `json:"capacite"`
	PrixNuitCents int64    `json:"prixNuitCents"`
	Equipements   []string `json:"equipements"`
}

// Traduction d'une annonce dans une autre langue que le français.
type Traduction struct {
	Langue      Langue `json:"langue"`
	Nom         string `json:"nom"`
	Description string `json:"description"`
	// Relue par une personne qui parle la langue : la page est alors proposée aux moteurs de recherche.
	Relue bool `json:"relue"`
	// ARevoir : le texte français a changé depuis la traduction.
	ARevoir bool `json:"aRevoir"`
}

// SaisieTraduction : un nom vide retire la traduction.
type SaisieTraduction struct {
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Relue       bool   `json:"relue"`
}

// ListeAnnonces est une page de la liste des annonces de l'équipe ou d'un propriétaire.
type ListeAnnonces struct {
	Annonces []Annonce `json:"annonces"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	Pages    int       `json:"pages"`
}
