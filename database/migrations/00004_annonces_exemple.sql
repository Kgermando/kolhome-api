-- +goose Up
-- Une « Annonce d'exemple » sert à la démonstration locale : ni vérifiée, ni indexée, ni réservable.
-- L'API ne la montre que si DEMO=true, ce que la production refuse.
ALTER TABLE logements ADD COLUMN exemple boolean NOT NULL DEFAULT false;
ALTER TABLE logements DROP CONSTRAINT publication_autorisee;
ALTER TABLE logements ADD CONSTRAINT publication_autorisee CHECK (
    statut <> 'publie'
    OR (publie_le IS NOT NULL AND (exemple OR (commission_bps IS NOT NULL AND verifie_le IS NOT NULL)))
);
ALTER TABLE logements ADD CONSTRAINT exemple_jamais_verifie CHECK (NOT exemple OR verifie_le IS NULL);

-- +goose Down
DELETE FROM logements WHERE exemple;
ALTER TABLE logements DROP CONSTRAINT exemple_jamais_verifie;
ALTER TABLE logements DROP CONSTRAINT publication_autorisee;
ALTER TABLE logements ADD CONSTRAINT publication_autorisee CHECK (
    statut <> 'publie'
    OR (commission_bps IS NOT NULL AND verifie_le IS NOT NULL AND publie_le IS NOT NULL)
);
ALTER TABLE logements DROP COLUMN exemple;
