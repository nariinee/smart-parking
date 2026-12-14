
CREATE TABLE IF NOT EXISTS parking_zones (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    address VARCHAR(255) NOT NULL,
    capacity INTEGER
        CHECK (capacity > 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO parking_zones (id, name, address, capacity)
VALUES
    (
        '11111111-1111-1111-1111-111111111111',
        'Zone A',
        'Address to be specified',
        NULL
    ),
    (
        '11111111-1111-4111-8111-111111111111',
        'Zone B',
        'Address to be specified',
        NULL
    )
ON CONFLICT (id) DO NOTHING;

ALTER TABLE parking_sessions
ADD CONSTRAINT fk_parking_sessions_zone
FOREIGN KEY (zone_id)
REFERENCES parking_zones(id);

CREATE INDEX IF NOT EXISTS idx_parking_sessions_zone_id
ON parking_sessions(zone_id);
