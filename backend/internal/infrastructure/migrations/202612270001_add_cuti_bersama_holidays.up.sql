-- Allow 'cuti_bersama' in supporting.holidays.type so joint leave can be synced,
-- displayed with a yellow label, and excluded from working days.
ALTER TABLE supporting.holidays
    DROP CONSTRAINT IF EXISTS holidays_type_check;

ALTER TABLE supporting.holidays
    ADD CONSTRAINT holidays_type_check CHECK (type IN ('libur_nasional', 'cuti_bersama', 'custom'));
