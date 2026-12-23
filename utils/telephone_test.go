package utils

import "testing"

func TestTelephone(t *testing.T) {
	for saisie, voulu := range map[string]string{
		"0990 000 001": "+243990000001", "+243 990-000-001": "+243990000001",
		"243990000001": "+243990000001", "0032470123456": "+32470123456",
		"123": "", "abc": "", "": "",
	} {
		n, ok := Telephone(saisie)
		if ok != (voulu != "") || (ok && n != voulu) {
			t.Errorf("%q : obtenu %q, %v", saisie, n, ok)
		}
	}
}
