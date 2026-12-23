// Package logement lit les logements publiés.
package logement

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
	// avecExemples montre aussi les annonces d'exemple (démonstration locale).
	avecExemples bool
}

func New(db *pgxpool.Pool, avecExemples bool) *Repository {
	return &Repository{db: db, avecExemples: avecExemples}
}

// colonnes communes à la liste et à la fiche. $1 = langue.
const colonnes = `
    l.id, l.slug, l.type,
    coalesce(t.nom, fr.nom), coalesce(t.langue, 'fr'),
    q.slug, q.nom, l.chambres, l.capacite, l.prix_nuit_cents,
    l.verifie_le IS NOT NULL, l.exemple, l.publie_le,
    (SELECT coalesce(sum(upper(n) - lower(n)), 0) >= 30 FROM (
        SELECT o.periode * daterange(j, j + 30) AS n FROM occupations o,
            (SELECT (now() AT TIME ZONE 'Africa/Lubumbashi')::date AS j) a
        WHERE o.logement_id = l.id AND o.periode && daterange(j, j + 30)) p),
    ARRAY(SELECT e.code FROM logement_equipements le JOIN equipements e ON e.id = le.equipement_id
          WHERE le.logement_id = l.id ORDER BY e.position)`

const jointures = `
FROM logements l
JOIN quartiers q ON q.id = l.quartier_id
JOIN logement_traductions fr ON fr.logement_id = l.id AND fr.langue = 'fr'
LEFT JOIN logement_traductions t ON t.logement_id = l.id AND t.langue = $1`
