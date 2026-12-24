-- +goose Up
-- Journal des actions : connexions et changements faits par les comptes connectés (comptes, argent,
-- logements, réglages). Lu par l'admin. Une ligne n'est jamais modifiée.
CREATE TABLE journal (
    id        uuid PRIMARY KEY DEFAULT uuidv7(),
    cree_le   timestamptz NOT NULL DEFAULT now(),
    -- NULL : tentative de connexion sans compte reconnu.
    auteur_id uuid REFERENCES utilisateurs (id) ON DELETE SET NULL,
    -- Méthode et route, ex. « PUT /admin/utilisateurs/:id/role » ; le site en fait un libellé.
    action    text NOT NULL CHECK (btrim(action) <> ''),
    statut    integer NOT NULL,
    cible_id  uuid,
    -- Précision courte, ex. le nouveau rôle (« admin ») ou « desactive ».
    detail    text NOT NULL DEFAULT '',
    ip        text NOT NULL DEFAULT ''
);

CREATE INDEX journal_recent ON journal (cree_le DESC, id DESC);
CREATE INDEX journal_par_auteur ON journal (auteur_id, cree_le DESC);
CREATE INDEX journal_par_cible ON journal (cible_id, cree_le DESC) WHERE cible_id IS NOT NULL;

-- +goose Down
DROP TABLE journal;
