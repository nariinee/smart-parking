
CREATE TABLE IF NOT EXISTS invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    session_id UUID NOT NULL UNIQUE
        REFERENCES parking_sessions(id),

    duration_minutes INTEGER NOT NULL
        CHECK (duration_minutes >= 0),

    amount NUMERIC(10, 2) NOT NULL
        CHECK (amount >= 0),

    payment_status VARCHAR(30) NOT NULL DEFAULT 'PENDING'
        CHECK (
            payment_status IN (
                'PENDING',
                'PAID',
                'FAILED'
            )
        ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
