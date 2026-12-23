-- +goose Up
CREATE TABLE quartiers (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    nom        text NOT NULL UNIQUE,
    position   integer NOT NULL DEFAULT 0,
    actif      boolean NOT NULL DEFAULT true,
    cree_le    timestamptz NOT NULL DEFAULT now(),
    modifie_le timestamptz NOT NULL DEFAULT now()
);

-- relue = false : traduction en brouillon, la page reste en noindex dans cette langue.
CREATE TABLE quartier_traductions (
    quartier_id uuid NOT NULL REFERENCES quartiers (id) ON DELETE CASCADE,
    langue      text NOT NULL CHECK (langue IN ('fr', 'en', 'sw')),
    texte       text NOT NULL CHECK (btrim(texte) <> ''),
    relue       boolean NOT NULL DEFAULT false,
    modifie_le  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (quartier_id, langue)
);

INSERT INTO quartiers (slug, nom, position) VALUES
    ('golf', 'Golf', 1),
    ('mutoshi', 'Mutoshi', 2),
    ('joli-site', 'Joli Site', 3),
    ('centre-ville', 'Centre-ville', 4);

INSERT INTO quartier_traductions (quartier_id, langue, texte, relue)
SELECT id, 'fr', format('Logements meublés à louer à la nuitée, quartier %s, à Kolwezi.', nom), true FROM quartiers
UNION ALL
SELECT id, 'en', format('Furnished homes to rent by the night in %s, Kolwezi.', nom), false FROM quartiers;

-- +goose Down
DROP TABLE quartier_traductions;
DROP TABLE quartiers;
