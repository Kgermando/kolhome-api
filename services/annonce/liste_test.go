package annonce

import "testing"

func TestNombrePages(t *testing.T) {
	cas := map[int]int{0: 1, 1: 1, 20: 1, 21: 2, 40: 2, 41: 3}
	for total, attendu := range cas {
		if obtenu := nombrePages(total); obtenu != attendu {
			t.Errorf("nombrePages(%d) = %d, attendu %d", total, obtenu, attendu)
		}
	}
}
