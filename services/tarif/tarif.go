// Package tarif calcule les montants d'un séjour. Tout est en entiers : centimes de dollar et francs.
package tarif

import "github.com/kgermando/kolhome-api/models"

type Entree struct {
	PrixNuitCents int64
	Nuits         int
	CommissionBps int
	AcomptePct    int
	// VendeurE4 est le taux BCC vendeur ; zéro s'il est inconnu.
	VendeurE4 int64
}

type Tarif struct {
	Total, Acompte, Solde             models.Montant
	CommissionCents, PartProprietaire int64
}

func Calculer(e Entree) Tarif {
	total := e.PrixNuitCents * int64(e.Nuits)
	acompte := diviserHaut(total*int64(e.AcomptePct), 100)
	commission := (total*int64(e.CommissionBps) + 5_000) / 10_000
	t := Tarif{
		Total: models.Montant{Cents: total}, Acompte: models.Montant{Cents: acompte},
		Solde:           models.Montant{Cents: total - acompte},
		CommissionCents: commission, PartProprietaire: total - commission,
	}
	if e.VendeurE4 > 0 {
		totalCDF, acompteCDF := enFrancs(total, e.VendeurE4), enFrancs(acompte, e.VendeurE4)
		// Le solde est la différence : acompte + solde donnent toujours le total exact.
		soldeCDF := totalCDF - acompteCDF
		t.Total.CDF, t.Acompte.CDF, t.Solde.CDF = &totalCDF, &acompteCDF, &soldeCDF
	}
	return t
}

// enFrancs arrondit au franc supérieur.
func enFrancs(cents, tauxE4 int64) int64 { return diviserHaut(cents*tauxE4, 100*10_000) }

func diviserHaut(a, b int64) int64 { return (a + b - 1) / b }
