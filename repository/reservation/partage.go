package reservation

// Partage de l'argent d'une réservation, en SQL, pour une réservation nommée « r ».
//
// Séjour confirmé : le partage figé à la réservation. Réservation annulée : ce que KolHome garde
// (payé moins remboursé) est partagé au même taux de commission. Rien n'est gardé quand KolHome ou le
// propriétaire annule, puisque tout est remboursé.
const (
	// Garde : payé et confirmé, moins tous les remboursements dus ou faits. En bigint : sum() rend un numeric,
	// et la division de commissionGardee doit rester entière pour que commission + part = garde.
	Garde = `((SELECT coalesce(sum(pg.montant_cents), 0) FROM paiements pg WHERE pg.reservation_id = r.id AND pg.statut = 'confirme')
    - (SELECT coalesce(sum(rg.montant_cents), 0) FROM remboursements rg WHERE rg.reservation_id = r.id))::bigint`
	commissionGardee = `((` + Garde + ` * r.commission_bps + 5000) / 10000)`
	// Commission revenant à KolHome.
	Commission = `(CASE WHEN r.statut = 'annulee' THEN ` + commissionGardee + ` ELSE r.commission_cents END)::bigint`
	// Part revenant au propriétaire.
	Part = `(CASE WHEN r.statut = 'annulee' THEN ` + Garde + ` - ` + commissionGardee + ` ELSE r.part_proprietaire_cents END)::bigint`
	// Partagee : réservation dont une part revient au propriétaire, une fois versée ou non.
	Partagee = `(r.statut = 'confirmee' OR (r.statut = 'annulee' AND ` + Garde + ` > 0))`
)
