-- 0002_area_savings_fields.sql
-- Permite marcar áreas como ahorro/inversión y configurar una cotización USD opcional.

ALTER TABLE areas ADD COLUMN is_savings INTEGER NOT NULL DEFAULT 0 CHECK (is_savings IN (0, 1));
ALTER TABLE areas ADD COLUMN savings_usd_rate REAL CHECK (savings_usd_rate IS NULL OR savings_usd_rate > 0);
