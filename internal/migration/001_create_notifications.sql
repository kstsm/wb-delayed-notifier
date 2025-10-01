-- +goose Up
CREATE TABLE IF NOT EXISTS notifications
(
    id          UUID PRIMARY KEY,
    telegram_id BIGINT      NOT NULL,
    channel     VARCHAR(50) NOT NULL CHECK (channel IN ('telegram')),
    payload     TEXT        NOT NULL,
    send_at     TIMESTAMPTZ NOT NULL,
    status      VARCHAR(20) NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'cancelled', 'failed')),
    attempts    INT         NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_error  TEXT
);

CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications (status);
CREATE INDEX IF NOT EXISTS idx_notifications_send_at ON notifications (send_at);

-- +goose Down
DROP INDEX IF EXISTS idx_notifications_send_at;
DROP INDEX IF EXISTS idx_notifications_status;
DROP TABLE IF EXISTS notifications;