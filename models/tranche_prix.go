package models

// TranchePrix borne le prix d'une nuit : Min exclu, Max inclus. Ainsi 50 $ n'est
// que dans « Jusqu'à 50 $ ». Max à zéro : pas de plafond.
type TranchePrix struct{ MinCents, MaxCents int64 }

var tranches = map[string]TranchePrix{
	"":            {},
	"jusqu-a-50":  {MaxCents: 50_00},
	"50-a-100":    {MinCents: 50_00, MaxCents: 100_00},
	"100-a-150":   {MinCents: 100_00, MaxCents: 150_00},
	"plus-de-150": {MinCents: 150_00},
}

func TrouverTranche(code string) (TranchePrix, bool) {
	t, ok := tranches[code]
	return t, ok
}
