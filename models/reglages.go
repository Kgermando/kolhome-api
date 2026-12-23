package models

type Reglages struct {
	BlocageMinutes             int     `json:"blocageMinutes"`
	AcomptePct                 int     `json:"acomptePct"`
	RemboursementTotalHeures   int     `json:"remboursementTotalHeures"`
	RemboursementPartielHeures int     `json:"remboursementPartielHeures"`
	RemboursementPartielPct    int     `json:"remboursementPartielPct"`
	HeureArrivee               int     `json:"heureArrivee"`
	WhatsApp                   *string `json:"whatsapp"`
}

// Operateur est un compte mobile money de KolHome.
type Operateur struct {
	Code        string  `json:"code"`
	Nom         string  `json:"nom"`
	Numero      string  `json:"numero"`
	NomMarchand *string `json:"nomMarchand"`
}
