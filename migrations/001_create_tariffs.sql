
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS tariffs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL,

    price_per_hour NUMERIC(10, 2) NOT NULL
        CHECK (price_per_hour > 0),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO tariffs (name, price_per_hour)
VALUES
    ('Standard', 100.00),
    ('Premium', 150.00)
ON CONFLICT DO NOTHING;
