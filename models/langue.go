package models

type Langue string

const (
	Francais Langue = "fr"
	Anglais  Langue = "en"
	Swahili  Langue = "sw"
)

func (l Langue) Valide() bool {
	return l == Francais || l == Anglais || l == Swahili
}
