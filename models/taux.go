package models

import (
	"github.com/google/uuid"
)

// Taux vaut pour 1 dollar, en dix-millièmes de franc. Le jour est au format AAAA-MM-JJ.
type Taux struct {
	ID        uuid.UUID `json:"-"`
	Jour      string    `json:"jour"`
	MoyenE4   int64     `json:"-"`
	VendeurE4 int64     `json:"cdfParUsdE4"`
}
