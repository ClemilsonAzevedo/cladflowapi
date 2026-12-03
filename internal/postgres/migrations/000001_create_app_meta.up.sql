CREATE TABLE IF NOT EXISTS app_meta (
    id BIGSERIAL PRIMARY KEY,
    key TEXT NOT NULL UNIQUE,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_meta (key, value)
VALUES ('service', 'cladflowapi')
ON CONFLICT (key) DO NOTHING;
