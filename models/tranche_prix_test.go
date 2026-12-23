package models

import "testing"

func TestChaquePrixDansUneSeuleTranche(t *testing.T) {
	attendu := map[int64]string{
		50_00: "jusqu-a-50", 50_01: "50-a-100", 100_00: "50-a-100",
		100_01: "100-a-150", 150_00: "100-a-150", 150_01: "plus-de-150",
	}
	for prix, voulu := range attendu {
		var trouvees []string
		for code, t := range tranches {
			if code != "" && prix > t.MinCents && (t.MaxCents == 0 || prix <= t.MaxCents) {
				trouvees = append(trouvees, code)
			}
		}
		if len(trouvees) != 1 || trouvees[0] != voulu {
			t.Errorf("%d : obtenu %v, attendu %s", prix, trouvees, voulu)
		}
	}
}
