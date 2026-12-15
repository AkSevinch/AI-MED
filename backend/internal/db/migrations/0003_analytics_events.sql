-- G-1/G-2: обезличенные события использования (без медицинских значений)
CREATE TABLE IF NOT EXISTS analytics_events (
    id         BIGSERIAL PRIMARY KEY,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    name       VARCHAR(64) NOT NULL,
    props      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_analytics_events_name_created
    ON analytics_events (name, created_at);
CREATE INDEX IF NOT EXISTS idx_analytics_events_user_created
    ON analytics_events (user_id, created_at);
