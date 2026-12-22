-- In-app notifications (broadcast model).
--
-- Deviation from ERD 004-erd-database.md §2.8: `recipient_user_id` is omitted
-- because the IAM/users table does not exist yet (no user system in the
-- backend; extractActorUUID still returns uuid.Nil). Notifications are
-- broadcast: every staff member sees the same list. When a user system lands,
-- add `recipient_user_id UUID NULL REFERENCES iam.users(id)` and a
-- notification_reads table for per-user read state.

CREATE TABLE IF NOT EXISTS supporting.notifications (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sup_notif_unread
    ON supporting.notifications(created_at DESC)
    WHERE is_read = false;
CREATE INDEX IF NOT EXISTS idx_sup_notif_created
    ON supporting.notifications(created_at DESC);
