-- +goose Up
-- Les colonnes d'authentification arrivent avec le lot « comptes et réservation ».
CREATE TABLE utilisateurs (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    role        text NOT NULL CHECK (role IN ('client', 'proprietaire', 'admin')),
    nom_complet text NOT NULL CHECK (btrim(nom_complet) <> ''),
    telephone   text NOT NULL UNIQUE CHECK (telephone ~ '^\+[1-9][0-9]{7,14}$'),
    email       text,
    langue      text NOT NULL DEFAULT 'fr' CHECK (langue IN ('fr', 'en', 'sw')),
    actif       boolean NOT NULL DEFAULT true,
    cree_le     timestamptz NOT NULL DEFAULT now(),
    modifie_le  timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX utilisateurs_email_unique ON utilisateurs (lower(email)) WHERE email IS NOT NULL;

-- +goose Down
DROP TABLE utilisateurs;
