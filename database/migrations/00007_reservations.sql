-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- Les montants, le taux et la commission sont figés à la création.
CREATE TABLE reservations (
    id                      uuid PRIMARY KEY DEFAULT uuidv7(),
    reference               text NOT NULL UNIQUE,
    logement_id             uuid NOT NULL REFERENCES logements (id),
    client_id               uuid NOT NULL REFERENCES utilisateurs (id),
    statut                  text NOT NULL DEFAULT 'attente_acompte' CHECK (statut IN
                            ('attente_acompte', 'acompte_a_verifier', 'confirmee', 'annulee', 'expiree', 'rejetee')),
    arrivee                 date NOT NULL,
    depart                  date NOT NULL,
    personnes               smallint NOT NULL CHECK (personnes > 0),
    prix_nuit_cents         bigint NOT NULL CHECK (prix_nuit_cents > 0),
    total_cents             bigint NOT NULL CHECK (total_cents > 0),
    acompte_cents           bigint NOT NULL CHECK (acompte_cents > 0 AND acompte_cents <= total_cents),
    commission_bps          integer NOT NULL,
    commission_cents        bigint NOT NULL,
    part_proprietaire_cents bigint NOT NULL,
    taux_id                 uuid REFERENCES taux_change (id),
    total_cdf               bigint,
    acompte_cdf             bigint,
    expire_le               timestamptz NOT NULL,
    solde_avant             date NOT NULL,
    cree_le                 timestamptz NOT NULL DEFAULT now(),
    modifie_le              timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sejour_valide CHECK (depart > arrivee),
    CONSTRAINT total_coherent CHECK (total_cents = prix_nuit_cents * (depart - arrivee)),
    CONSTRAINT partage_coherent CHECK (commission_cents + part_proprietaire_cents = total_cents),
    CONSTRAINT francs_complets CHECK (num_nonnulls(taux_id, total_cdf, acompte_cdf) IN (0, 3))
);
CREATE INDEX reservations_client ON reservations (client_id, cree_le DESC);
CREATE INDEX reservations_a_expirer ON reservations (expire_le) WHERE statut = 'attente_acompte';

-- Dates prises, par une réservation ou par le propriétaire. Le jour du départ reste libre : [arrivée, départ).
CREATE TABLE occupations (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    logement_id    uuid NOT NULL REFERENCES logements (id) ON DELETE CASCADE,
    periode        daterange NOT NULL CHECK (NOT isempty(periode) AND NOT lower_inf(periode) AND NOT upper_inf(periode)),
    reservation_id uuid UNIQUE REFERENCES reservations (id) ON DELETE CASCADE,
    cree_le        timestamptz NOT NULL DEFAULT now(),
    -- La base refuse deux séjours qui se chevauchent, même validés au même instant.
    CONSTRAINT dates_libres EXCLUDE USING gist (logement_id WITH =, periode WITH &&)
);

CREATE TABLE paiements (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    reservation_id uuid NOT NULL REFERENCES reservations (id),
    type           text NOT NULL CHECK (type IN ('acompte', 'solde')),
    -- « manuel » aujourd'hui ; un agrégateur aura son propre nom.
    fournisseur    text NOT NULL DEFAULT 'manuel',
    operateur      text NOT NULL REFERENCES operateurs_paiement (code),
    reference      text NOT NULL CHECK (reference = upper(reference)),
    devise         text NOT NULL CHECK (devise IN ('USD', 'CDF')),
    montant_cents  bigint NOT NULL CHECK (montant_cents > 0),
    montant_cdf    bigint CHECK (montant_cdf > 0),
    statut         text NOT NULL DEFAULT 'a_verifier' CHECK (statut IN ('a_verifier', 'confirme', 'rejete')),
    declare_le     timestamptz NOT NULL DEFAULT now(),
    decide_par     uuid REFERENCES utilisateurs (id),
    decide_le      timestamptz,
    motif_rejet    text,
    CONSTRAINT montant_en_francs CHECK ((devise = 'CDF') = (montant_cdf IS NOT NULL))
);
-- Une transaction ne paie qu'une fois, et une réservation n'a qu'un acompte et un solde en cours.
CREATE UNIQUE INDEX paiement_reference_unique ON paiements (operateur, reference) WHERE statut <> 'rejete';
CREATE UNIQUE INDEX paiement_unique_par_type ON paiements (reservation_id, type) WHERE statut <> 'rejete';

CREATE TABLE remboursements (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    reservation_id uuid NOT NULL REFERENCES reservations (id),
    montant_cents  bigint NOT NULL CHECK (montant_cents > 0),
    motif          text NOT NULL,
    statut         text NOT NULL DEFAULT 'a_faire' CHECK (statut IN ('a_faire', 'fait')),
    cree_le        timestamptz NOT NULL DEFAULT now(),
    fait_par       uuid REFERENCES utilisateurs (id),
    fait_le        timestamptz
);

CREATE TABLE reservation_evenements (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    reservation_id uuid NOT NULL REFERENCES reservations (id) ON DELETE CASCADE,
    type           text NOT NULL,
    auteur_id      uuid REFERENCES utilisateurs (id),
    cree_le        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reservation_evenements_reservation ON reservation_evenements (reservation_id, cree_le);

-- +goose Down
DROP TABLE reservation_evenements, remboursements, paiements, occupations, reservations;
DROP EXTENSION btree_gist;
