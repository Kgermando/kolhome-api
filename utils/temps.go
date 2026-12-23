package utils

import "time"

// Kolwezi est à UTC+2 toute l'année.
var Kolwezi = time.FixedZone("Africa/Lubumbashi", 2*60*60)

const FormatJour = "2006-01-02"

// Aujourdhui est la date à Kolwezi, à minuit UTC pour compter les jours sans décalage.
func Aujourdhui(maintenant time.Time) time.Time {
	a, m, j := maintenant.In(Kolwezi).Date()
	return time.Date(a, m, j, 0, 0, 0, 0, time.UTC)
}
