-- +goose Up
-- uuidv7() est native à partir de PostgreSQL 18. Sur une version plus ancienne
-- (13 à 17), on crée une fonction équivalente : 48 bits d'horodatage en
-- millisecondes, puis des bits aléatoires, version 7 et variante RFC 9562.
-- +goose StatementBegin
DO $migration$
BEGIN
    IF to_regprocedure('uuidv7()') IS NULL THEN
        CREATE FUNCTION public.uuidv7() RETURNS uuid
        LANGUAGE sql VOLATILE PARALLEL SAFE
        AS $fonction$
            SELECT encode(
                set_bit(set_bit(
                    overlay(uuid_send(gen_random_uuid())
                        PLACING substring(int8send(floor(extract(epoch FROM clock_timestamp()) * 1000)::bigint) FROM 3)
                        FROM 1 FOR 6),
                    52, 1), 53, 1),
                'hex')::uuid
        $fonction$;
    END IF;
END
$migration$;
-- +goose StatementEnd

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
DROP FUNCTION IF EXISTS public.uuidv7();
