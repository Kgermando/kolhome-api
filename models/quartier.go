package models

import "github.com/google/uuid"

type Quartier struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Nom  string    `json:"nom"`
	// Texte dans la langue demandée, ou en français si la traduction manque.
	Texte       string `json:"texte"`
	LangueTexte Langue `json:"langueTexte"`
	// Langues dont le texte est traduit et relu.
	Langues []Langue `json:"langues"`
}
