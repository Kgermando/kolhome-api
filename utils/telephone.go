package utils

import (
	"regexp"
	"strings"
)

var (
	separateurs   = strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "")
	local         = regexp.MustCompile(`^0[1-9][0-9]{8}$`)
	international = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// Telephone normalise un numéro : « 0990 000 001 » devient « +243990000001 ».
func Telephone(saisie string) (string, bool) {
	n := separateurs.Replace(strings.TrimSpace(saisie))
	switch {
	case local.MatchString(n):
		return "+243" + n[1:], true
	case strings.HasPrefix(n, "00"):
		n = "+" + n[2:]
	case strings.HasPrefix(n, "243"):
		n = "+" + n
	}
	return n, international.MatchString(n)
}
