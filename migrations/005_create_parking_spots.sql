CREATE TABLE IF NOT EXISTS parking_spots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    zone_id UUID NOT NULL
        REFERENCES parking_zones(id),

    spot_number VARCHAR(20) NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE'
        CHECK (status IN ('AVAILABLE', 'OCCUPIED', 'UNAVAILABLE')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_parking_spot_number
        UNIQUE (zone_id, spot_number)
);

ALTER TABLE parking_sessions
ADD COLUMN IF NOT EXISTS spot_id UUID
REFERENCES parking_spots(id);

CREATE INDEX IF NOT EXISTS idx_parking_spots_available
ON parking_spots(zone_id, spot_number)
WHERE status = 'AVAILABLE';

CREATE INDEX IF NOT EXISTS idx_parking_sessions_spot_id
ON parking_sessions(spot_id);