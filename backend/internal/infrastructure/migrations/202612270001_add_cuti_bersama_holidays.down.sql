DELETE FROM supporting.holidays WHERE type = 'cuti_bersama';

ALTER TABLE supporting.holidays
    DROP CONSTRAINT IF EXISTS holidays_type_check;

ALTER TABLE supporting.holidays
    ADD CONSTRAINT holidays_type_check CHECK (type IN ('libur_nasional', 'custom'));
