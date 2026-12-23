-- +goose Up
-- Francs congolais pour 1 dollar, en dix-millièmes (23181300 = 2 318,1300 FC).
CREATE TABLE taux_change (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    jour       date NOT NULL,
    moyen_e4   bigint NOT NULL CHECK (moyen_e4 > 0),
    vendeur_e4 bigint NOT NULL CHECK (vendeur_e4 >= moyen_e4),
    source     text NOT NULL CHECK (source IN ('automatique', 'manuelle')),
    -- suspect : écart trop grand avec la veille, inutilisé tant que l'équipe ne l'a pas validé.
    statut     text NOT NULL CHECK (statut IN ('valide', 'suspect', 'refuse')),
    auteur_id  uuid REFERENCES utilisateurs (id),
    cree_le    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT auteur_si_manuelle CHECK (source <> 'manuelle' OR auteur_id IS NOT NULL)
);
CREATE UNIQUE INDEX taux_automatique_par_jour ON taux_change (jour) WHERE source = 'automatique';
CREATE INDEX taux_valides ON taux_change (jour DESC, cree_le DESC) WHERE statut = 'valide';

-- Une seule ligne, modifiable par l'équipe sans toucher au code.
CREATE TABLE reglages (
    unique_ligne               boolean PRIMARY KEY DEFAULT true CHECK (unique_ligne),
    blocage_minutes            integer NOT NULL DEFAULT 30 CHECK (blocage_minutes BETWEEN 5 AND 1440),
    acompte_pct                integer NOT NULL DEFAULT 50 CHECK (acompte_pct BETWEEN 1 AND 100),
    remboursement_total_heures integer NOT NULL DEFAULT 168 CHECK (remboursement_total_heures >= remboursement_partiel_heures),
    remboursement_partiel_heures integer NOT NULL DEFAULT 48 CHECK (remboursement_partiel_heures >= 0),
    remboursement_partiel_pct  integer NOT NULL DEFAULT 50 CHECK (remboursement_partiel_pct BETWEEN 0 AND 100),
    heure_arrivee              integer NOT NULL DEFAULT 14 CHECK (heure_arrivee BETWEEN 0 AND 23),
    whatsapp                   text CHECK (whatsapp ~ '^\+[1-9][0-9]{7,14}$'),
    modifie_par                uuid REFERENCES utilisateurs (id),
    modifie_le                 timestamptz NOT NULL DEFAULT now()
);
INSERT INTO reglages DEFAULT VALUES;

-- Sans numéro marchand, l'opérateur n'est pas proposé au client.
CREATE TABLE operateurs_paiement (
    code         text PRIMARY KEY CHECK (code IN ('mpesa', 'airtel', 'orange')),
    nom          text NOT NULL,
    numero       text,
    nom_marchand text,
    position     integer NOT NULL
);
INSERT INTO operateurs_paiement (code, nom, position) VALUES
    ('mpesa', 'M-Pesa', 1), ('airtel', 'Airtel Money', 2), ('orange', 'Orange Money', 3);

-- +goose Down
DROP TABLE operateurs_paiement, reglages, taux_change;
