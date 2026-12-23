package demo

import depot "github.com/kgermando/kolhome-api/repository/demo"

const description = "Annonce d'exemple pour la démonstration locale. Ce logement n'existe pas."

func exemples() []depot.Annonce {
	base := []string{"wifi", "groupe-electrogene", "gardien"}
	complet := []string{"wifi", "groupe-electrogene", "climatisation", "parking", "gardien", "eau-chaude", "cuisine-equipee", "television"}
	return []depot.Annonce{
		{
			Slug: "exemple-studio-centre-ville", Quartier: "centre-ville", Type: "appartement",
			Nom: "Studio Centre-ville", NomAnglais: "City centre studio", Description: description,
			Chambres: 0, Capacite: 2, PrixNuitCents: 45_00, Equipements: base,
		},
		{
			Slug: "exemple-appartement-2-chambres-mutoshi", Quartier: "mutoshi", Type: "appartement",
			Nom: "Appartement 2 chambres", NomAnglais: "2-bedroom apartment", Description: description,
			Chambres: 2, Capacite: 4, PrixNuitCents: 80_00, Equipements: complet,
		},
		{
			Slug: "exemple-maison-3-chambres-golf", Quartier: "golf", Type: "maison",
			Nom: "Maison 3 chambres", NomAnglais: "3-bedroom house", Description: description,
			Chambres: 3, Capacite: 6, PrixNuitCents: 160_00, Equipements: complet,
		},
		{
			Slug: "exemple-appartement-1-chambre-joli-site", Quartier: "joli-site", Type: "appartement",
			Nom: "Appartement 1 chambre", NomAnglais: "1-bedroom apartment", Description: description,
			Chambres: 1, Capacite: 2, PrixNuitCents: 50_00, Equipements: base,
		},
		{
			Slug: "exemple-maison-2-chambres-mutoshi", Quartier: "mutoshi", Type: "maison",
			Nom: "Maison 2 chambres", NomAnglais: "2-bedroom house", Description: description,
			Chambres: 2, Capacite: 5, PrixNuitCents: 120_00, Equipements: complet,
		},
		{
			Slug: "exemple-appartement-3-chambres-golf", Quartier: "golf", Type: "appartement",
			Nom: "Appartement 3 chambres", NomAnglais: "3-bedroom apartment", Description: description,
			Chambres: 3, Capacite: 6, PrixNuitCents: 100_00, Equipements: complet,
		},
	}
}
