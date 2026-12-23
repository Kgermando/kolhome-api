package models

import "github.com/google/uuid"

type Role string

const (
	RoleClient       Role = "client"
	RoleProprietaire Role = "proprietaire"
	RoleAdmin        Role = "admin"
	// RoleEquipe : membre de l'équipe KolHome, sans accès aux commissions, versements et réglages.
	RoleEquipe Role = "equipe"
)

// KolHome dit si le compte fait partie de l'équipe KolHome.
func (r Role) KolHome() bool { return r == RoleAdmin || r == RoleEquipe }

type Utilisateur struct {
	ID        uuid.UUID `json:"id"`
	Role      Role      `json:"role"`
	Nom       string    `json:"nom"`
	Telephone string    `json:"telephone"`
	Langue    Langue    `json:"langue"`
}
