-- +goose Up
ALTER TABLE utilisateurs ADD COLUMN mot_de_passe_hash text;

-- Seule l'empreinte du jeton est gardée : une fuite de la base ne permet pas de se connecter.
CREATE TABLE sessions (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    utilisateur_id uuid NOT NULL REFERENCES utilisateurs (id) ON DELETE CASCADE,
    jeton_hash     bytea NOT NULL UNIQUE,
    expire_le      timestamptz NOT NULL,
    cree_le        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_utilisateur ON sessions (utilisateur_id);
CREATE INDEX sessions_expiration ON sessions (expire_le);

-- +goose Down
DROP TABLE sessions;
ALTER TABLE utilisateurs DROP COLUMN mot_de_passe_hash;
