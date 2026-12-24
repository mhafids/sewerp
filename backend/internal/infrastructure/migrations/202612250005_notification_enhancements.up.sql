ALTER TABLE supporting.notifications
    ADD COLUMN IF NOT EXISTS dedupe_key VARCHAR(200) NULL,
    ADD COLUMN IF NOT EXISTS category VARCHAR(30) NOT NULL DEFAULT 'system',
    ADD COLUMN IF NOT EXISTS event VARCHAR(80) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS entity_type VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS entity_id VARCHAR(64) NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_sup_notif_dedupe
    ON supporting.notifications(dedupe_key)
    WHERE dedupe_key IS NOT NULL AND dedupe_key <> '';

CREATE TABLE IF NOT EXISTS supporting.notification_reads (
    notification_id UUID NOT NULL REFERENCES supporting.notifications(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    read_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (notification_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_sup_notif_reads_user ON supporting.notification_reads(user_id, read_at DESC);
