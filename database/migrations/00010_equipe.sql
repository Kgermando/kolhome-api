-- +goose Up
-- « equipe » : confirme les paiements et suit les séjours, sans toucher aux commissions, versements et réglages.
ALTER TABLE utilisateurs DROP CONSTRAINT utilisateurs_role_check;
ALTER TABLE utilisateurs ADD CONSTRAINT utilisateurs_role_check CHECK (role IN ('client', 'proprietaire', 'equipe', 'admin'));

-- +goose Down
ALTER TABLE utilisateurs DROP CONSTRAINT utilisateurs_role_check;
ALTER TABLE utilisateurs ADD CONSTRAINT utilisateurs_role_check CHECK (role IN ('client', 'proprietaire', 'admin'));
