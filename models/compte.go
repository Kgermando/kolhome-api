package models

import "time"

// CompteGere : un compte vu par l'admin, avec son état et sa dernière connexion.
type CompteGere struct {
	Utilisateur
	Actif             bool       `json:"actif"`
	CreeLe            time.Time  `json:"creeLe"`
	DerniereConnexion *time.Time `json:"derniereConnexion"`
}

type ListeComptes struct {
	Comptes []CompteGere `json:"comptes"`
	Total   int          `json:"total"`
	Page    int          `json:"page"`
	Pages   int          `json:"pages"`
}
