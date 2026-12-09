
CREATE TABLE IF NOT EXISTS parking_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    car_number VARCHAR(20) NOT NULL,

    zone_id UUID NOT NULL,

    tariff_id UUID NOT NULL
        REFERENCES tariffs(id),

    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    ended_at TIMESTAMPTZ,

    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE'
        CHECK (
            status IN (
                'ACTIVE',
                'PENDING_PAYMENT',
                'PAID',
                'CLOSED'
            )
        ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS
    unique_active_car_session
ON parking_sessions (car_number)
WHERE status IN ('ACTIVE', 'PENDING_PAYMENT');
