DROP TABLE IF EXISTS supporting.notification_reads;
DROP INDEX IF EXISTS supporting.uq_sup_notif_dedupe;
ALTER TABLE supporting.notifications
    DROP COLUMN IF EXISTS dedupe_key,
    DROP COLUMN IF EXISTS category,
    DROP COLUMN IF EXISTS event,
    DROP COLUMN IF EXISTS entity_type,
    DROP COLUMN IF EXISTS entity_id;
