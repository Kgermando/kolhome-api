package recu

import (
	"fmt"
	"strings"
	"time"

	"github.com/kgermando/kolhome-api/models"
	"github.com/kgermando/kolhome-api/utils"
)

// milliers groupe les chiffres par trois avec le séparateur donné.
func milliers(n int64, sep string) string {
	signe := ""
	if n < 0 {
		signe, n = "-", -n
	}
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(c)
	}
	return signe + b.String()
}

// dollars : « 1 234,50 $ » en français, « $1,234.50 » sinon.
func dollars(cents int64, langue models.Langue) string {
	signe := ""
	if cents < 0 {
		signe, cents = "-", -cents
	}
	if langue == models.Francais {
		return fmt.Sprintf("%s%s,%02d $", signe, milliers(cents/100, " "), cents%100)
	}
	return fmt.Sprintf("%s$%s.%02d", signe, milliers(cents/100, ","), cents%100)
}

func francs(cdf int64, langue models.Langue) string {
	if langue == models.Francais {
		return milliers(cdf, " ") + " FC"
	}
	return milliers(cdf, ",") + " FC"
}

// montant : dollars, et francs entre parenthèses s'ils ont été figés.
func montant(m models.Montant, langue models.Langue) string {
	if m.CDF == nil {
		return dollars(m.Cents, langue)
	}
	return dollars(m.Cents, langue) + " (" + francs(*m.CDF, langue) + ")"
}

// jour : « 1 février 2027 » ; le texte tel quel s'il n'est pas une date.
func jour(texte string, t textes) string {
	d, err := time.ParseInLocation(utils.FormatJour, texte, utils.Kolwezi)
	if err != nil {
		return texte
	}
	return date(d, t)
}

func date(d time.Time, t textes) string {
	d = d.In(utils.Kolwezi)
	return fmt.Sprintf("%d %s %d", d.Day(), t.mois[d.Month()-1], d.Year())
}

var operateurs = map[string]string{"mpesa": "M-Pesa", "airtel": "Airtel Money", "orange": "Orange Money"}

func operateur(code string) string {
	if nom, ok := operateurs[code]; ok {
		return nom
	}
	return code
}
