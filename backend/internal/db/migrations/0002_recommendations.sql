-- FR12: рекомендации врача
CREATE TABLE IF NOT EXISTS doctor_recommendations (
    id                  SERIAL PRIMARY KEY,
    user_id             INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text                TEXT NOT NULL,
    recommendation_date DATE NOT NULL,
    specialty           VARCHAR(100),
    control_date        DATE,
    status              VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_doctor_recommendations_user ON doctor_recommendations (user_id);