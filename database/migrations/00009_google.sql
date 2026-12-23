-- +goose Up
-- Identifiant stable du compte Google (« sub ») : l'adresse e-mail peut changer, lui jamais.
ALTER TABLE utilisateurs ADD COLUMN google_sub text UNIQUE;

-- +goose Down
ALTER TABLE utilisateurs DROP COLUMN google_sub;
