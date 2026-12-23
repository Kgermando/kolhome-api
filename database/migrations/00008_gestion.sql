-- +goose Up
-- Argent versé à un propriétaire : un versement regroupe plusieurs réservations.
CREATE TABLE reversements (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    proprietaire_id uuid NOT NULL REFERENCES utilisateurs (id),
    montant_cents   bigint NOT NULL CHECK (montant_cents > 0),
    operateur       text NOT NULL REFERENCES operateurs_paiement (code),
    reference       text NOT NULL,
    fait_par        uuid NOT NULL REFERENCES utilisateurs (id),
    cree_le         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT reversement_reference_unique UNIQUE (operateur, reference)
);
CREATE INDEX reversements_proprietaire ON reversements (proprietaire_id, cree_le DESC);

ALTER TABLE reservations ADD COLUMN reversement_id uuid REFERENCES reversements (id);
CREATE INDEX reservations_logement ON reservations (logement_id, arrivee);
CREATE INDEX paiements_a_verifier ON paiements (declare_le) WHERE statut = 'a_verifier';

-- Ce que le propriétaire doit corriger quand l'équipe lui renvoie son annonce.
ALTER TABLE logements ADD COLUMN remarque text;

-- +goose Down
ALTER TABLE logements DROP COLUMN remarque;
DROP INDEX paiements_a_verifier;
DROP INDEX reservations_logement;
ALTER TABLE reservations DROP COLUMN reversement_id;
DROP TABLE reversements;
