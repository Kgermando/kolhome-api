package auth

import (
	"sync"
	"time"
)

const (
	essaisMax     = 10
	fenetreEssais = 15 * time.Minute
)

// limiteur compte les échecs de connexion par numéro. En mémoire : une seule instance de l'API suffit.
type limiteur struct {
	mu     sync.Mutex
	echecs map[string][]time.Time
}

func (l *limiteur) bloque(cle string, maintenant time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recents(cle, maintenant)) >= essaisMax
}

func (l *limiteur) echec(cle string, maintenant time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.echecs[cle] = append(l.recents(cle, maintenant), maintenant)
}

func (l *limiteur) reussite(cle string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.echecs, cle)
}

// nettoyer retire les numéros sans échec récent.
func (l *limiteur) nettoyer(maintenant time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for cle := range l.echecs {
		l.recents(cle, maintenant)
	}
}

func (l *limiteur) recents(cle string, maintenant time.Time) []time.Time {
	var gardes []time.Time
	for _, t := range l.echecs[cle] {
		if maintenant.Sub(t) < fenetreEssais {
			gardes = append(gardes, t)
		}
	}
	if len(gardes) == 0 {
		delete(l.echecs, cle)
	} else {
		l.echecs[cle] = gardes
	}
	return gardes
}
