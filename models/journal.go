package models

import (
	"time"

	"github.com/google/uuid"
)

// EntreeJournal : une action d'un compte, ou une tentative de connexion refusée (Auteur nil).
type EntreeJournal struct {
	ID     uuid.UUID     `json:"id"`
	CreeLe time.Time     `json:"creeLe"`
	Auteur *AuteurAction `json:"auteur"`
	Action string        `json:"action"`
	Statut int           `json:"statut"`
	Cible  *uuid.UUID    `json:"cible"`
	Detail string        `json:"detail"`
	IP     string        `json:"ip"`
}

type AuteurAction struct {
	ID   uuid.UUID `json:"id"`
	Nom  string    `json:"nom"`
	Role Role      `json:"role"`
}

type ListeJournal struct {
	Entrees []EntreeJournal `json:"entrees"`
	Total   int             `json:"total"`
	Page    int             `json:"page"`
	Pages   int             `json:"pages"`
}
