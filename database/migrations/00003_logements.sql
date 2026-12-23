-- +goose Up
CREATE TABLE logements (
    id                    uuid PRIMARY KEY DEFAULT uuidv7(),
    proprietaire_id       uuid NOT NULL REFERENCES utilisateurs (id),
    quartier_id           uuid NOT NULL REFERENCES quartiers (id),
    type                  text NOT NULL CHECK (type IN ('appartement', 'maison')),
    slug                  text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    statut                text NOT NULL DEFAULT 'brouillon'
                          CHECK (statut IN ('brouillon', 'soumis', 'publie', 'suspendu', 'archive')),
    chambres              smallint NOT NULL CHECK (chambres >= 0),
    capacite              smallint NOT NULL CHECK (capacite > 0),
    -- Prix de référence d'une nuit, en centimes de dollar.
    prix_nuit_cents       bigint NOT NULL CHECK (prix_nuit_cents > 0),
    -- Commission KolHome en points de base (1500 = 15 %), saisie par l'admin.
    commission_bps        integer CHECK (commission_bps BETWEEN 1500 AND 1800),
    commission_fixee_par  uuid REFERENCES utilisateurs (id),
    commission_fixee_le   timestamptz,
    -- Badge « Vérifié par KolHome ».
    verifie_par           uuid REFERENCES utilisateurs (id),
    verifie_le            timestamptz,
    publie_le             timestamptz,
    cree_le               timestamptz NOT NULL DEFAULT now(),
    modifie_le            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT commission_complete CHECK (
        num_nonnulls(commission_bps, commission_fixee_par, commission_fixee_le) IN (0, 3)
    ),
    CONSTRAINT verification_complete CHECK (num_nonnulls(verifie_par, verifie_le) IN (0, 2)),
    -- Pas de publication sans commission ni vérification.
    CONSTRAINT publication_autorisee CHECK (
        statut <> 'publie'
        OR (commission_bps IS NOT NULL AND verifie_le IS NOT NULL AND publie_le IS NOT NULL)
    )
);

CREATE INDEX logements_publies ON logements (quartier_id, prix_nuit_cents) WHERE statut = 'publie';
CREATE INDEX logements_proprietaire ON logements (proprietaire_id);

-- Historique : qui a fixé quelle commission, attribué ou retiré le badge, et quand.
CREATE TABLE logement_evenements (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    logement_id uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    auteur_id   uuid NOT NULL REFERENCES utilisateurs (id),
    type        text NOT NULL,
    details     jsonb NOT NULL DEFAULT '{}',
    cree_le     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX logement_evenements_logement ON logement_evenements (logement_id, cree_le);

CREATE TABLE logement_traductions (
    logement_id uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    langue      text NOT NULL CHECK (langue IN ('fr', 'en', 'sw')),
    nom         text NOT NULL CHECK (btrim(nom) <> ''),
    description text NOT NULL DEFAULT '',
    relue       boolean NOT NULL DEFAULT false,
    modifie_le  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (logement_id, langue)
);

-- Anciennes adresses, pour les redirections 301.
CREATE TABLE logement_anciens_slugs (
    slug        text PRIMARY KEY,
    logement_id uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    cree_le     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE equipements (
    id       uuid PRIMARY KEY DEFAULT uuidv7(),
    code     text NOT NULL UNIQUE,
    position integer NOT NULL DEFAULT 0
);

CREATE TABLE logement_equipements (
    logement_id   uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    equipement_id uuid NOT NULL REFERENCES equipements (id),
    PRIMARY KEY (logement_id, equipement_id)
);

INSERT INTO equipements (code, position) VALUES
    ('wifi', 1), ('groupe-electrogene', 2), ('climatisation', 3), ('parking', 4),
    ('gardien', 5), ('eau-chaude', 6), ('cuisine-equipee', 7), ('television', 8);

CREATE TABLE medias (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    logement_id uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    type        text NOT NULL CHECK (type IN ('photo', 'video')),
    piece       text CHECK (piece IN ('salon', 'chambre', 'cuisine', 'salle-de-bain', 'exterieur')),
    chemin      text NOT NULL UNIQUE,
    largeur     integer CHECK (largeur > 0),
    hauteur     integer CHECK (hauteur > 0),
    position    integer NOT NULL DEFAULT 0,
    cree_le     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT photo_decrite CHECK (
        type <> 'photo' OR (piece IS NOT NULL AND largeur IS NOT NULL AND hauteur IS NOT NULL)
    )
);
CREATE INDEX medias_logement ON medias (logement_id, position);

-- +goose Down
DROP TABLE medias, logement_equipements, equipements, logement_anciens_slugs,
    logement_traductions, logement_evenements, logements;
