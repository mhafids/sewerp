DROP INDEX IF EXISTS crm.idx_crm_surcharges_code_trgm;
ALTER TABLE IF EXISTS crm.surcharges DROP COLUMN IF EXISTS code;

DROP INDEX IF EXISTS supporting.idx_supporting_assets_code_trgm;
ALTER TABLE IF EXISTS supporting.assets DROP COLUMN IF EXISTS code;
