package recu

import "github.com/kgermando/kolhome-api/models"

// Textes du reçu client. L'anglais et le swahili sont des brouillons à faire relire, comme ceux du site.
type textes struct {
	titre, reference, emisLe, client, logement, sejour, nuits, personnes   string
	prix, acompte, solde, soldeAvant, paiements, remboursements, totalPaye string
	resteAPayer, statut, aucun, fait, aFaire, acompteType, soldeType       string
	pied, taux, montants, moyen, montant, nature                           string
	statuts                                                                map[models.StatutReservation]string
	mois                                                                   [12]string
}

var tousLesTextes = map[models.Langue]textes{
	models.Francais: {
		titre: "Reçu de réservation", reference: "Référence", emisLe: "Émis le", client: "Client",
		logement: "Logement", sejour: "Séjour", nuits: "nuits", personnes: "personnes",
		prix: "Prix du séjour", acompte: "Acompte", solde: "Solde", soldeAvant: "à payer avant le",
		paiements: "Paiements reçus", remboursements: "Remboursements", totalPaye: "Total payé",
		resteAPayer: "Reste à payer", statut: "Statut", aucun: "Aucun", fait: "fait", aFaire: "en cours",
		acompteType: "Acompte", soldeType: "Solde",
		pied:     "KolHome, Kolwezi. Reçu établi à partir des paiements confirmés par l'équipe KolHome.",
		taux:     "Montants en francs au taux BCC du",
		montants: "Montants", moyen: "Moyen", montant: "Montant", nature: "Nature",
		statuts: map[models.StatutReservation]string{
			models.AttenteAcompte: "en attente de paiement", models.AcompteAVerifier: "paiement en vérification",
			models.Confirmee: "confirmée", models.Annulee: "annulée", models.Expiree: "expirée", models.Rejetee: "refusée",
		},
		mois: [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	},
	models.Anglais: {
		titre: "Booking receipt", reference: "Reference", emisLe: "Issued on", client: "Guest",
		logement: "Property", sejour: "Stay", nuits: "nights", personnes: "guests",
		prix: "Price of the stay", acompte: "Deposit", solde: "Balance", soldeAvant: "due before",
		paiements: "Payments received", remboursements: "Refunds", totalPaye: "Total paid",
		resteAPayer: "Left to pay", statut: "Status", aucun: "None", fait: "done", aFaire: "in progress",
		acompteType: "Deposit", soldeType: "Balance",
		pied:     "KolHome, Kolwezi. Receipt based on payments confirmed by the KolHome team.",
		taux:     "Franc amounts at the BCC rate of",
		montants: "Amounts", moyen: "Method", montant: "Amount", nature: "Type",
		statuts: map[models.StatutReservation]string{
			models.AttenteAcompte: "awaiting payment", models.AcompteAVerifier: "payment being checked",
			models.Confirmee: "confirmed", models.Annulee: "cancelled", models.Expiree: "expired", models.Rejetee: "declined",
		},
		mois: [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	},
	models.Swahili: {
		titre: "Risiti ya uhifadhi", reference: "Kumbukumbu", emisLe: "Imetolewa tarehe", client: "Mteja",
		logement: "Makazi", sejour: "Kukaa", nuits: "usiku", personnes: "watu",
		prix: "Bei ya kukaa", acompte: "Malipo ya awali", solde: "Salio", soldeAvant: "kulipwa kabla ya",
		paiements: "Malipo yaliyopokelewa", remboursements: "Marejesho", totalPaye: "Jumla iliyolipwa",
		resteAPayer: "Kiasi kilichobaki", statut: "Hali", aucun: "Hakuna", fait: "imefanyika", aFaire: "inaendelea",
		acompteType: "Malipo ya awali", soldeType: "Salio",
		pied:     "KolHome, Kolwezi. Risiti kulingana na malipo yaliyothibitishwa na timu ya KolHome.",
		taux:     "Kiasi cha faranga kwa kiwango cha BCC cha",
		montants: "Kiasi", moyen: "Njia", montant: "Kiasi", nature: "Aina",
		statuts: map[models.StatutReservation]string{
			models.AttenteAcompte: "inasubiri malipo", models.AcompteAVerifier: "malipo yanakaguliwa",
			models.Confirmee: "imethibitishwa", models.Annulee: "imeghairiwa", models.Expiree: "imekwisha", models.Rejetee: "imekataliwa",
		},
		mois: [12]string{"Januari", "Februari", "Machi", "Aprili", "Mei", "Juni", "Julai", "Agosti", "Septemba", "Oktoba", "Novemba", "Desemba"},
	},
}

func textesDe(langue models.Langue) textes {
	if t, ok := tousLesTextes[langue]; ok {
		return t
	}
	return tousLesTextes[models.Francais]
}
