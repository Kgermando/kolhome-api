package logement

import (
	"testing"
	"time"
)

func TestEstNouveau(t *testing.T) {
	jour := 24 * time.Hour
	cas := map[time.Duration]bool{0: true, 14 * jour: true, 59 * jour: true, 61 * jour: false}
	for age, attendu := range cas {
		if obtenu := estNouveau(time.Now().Add(-age)); obtenu != attendu {
			t.Errorf("publié il y a %v : estNouveau = %v, attendu %v", age, obtenu, attendu)
		}
	}
}
