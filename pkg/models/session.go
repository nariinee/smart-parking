package models

import (
	"time"

	"github.com/google/uuid"
)

// Session описывает парковочную сессию.
type Session struct {
	ID        uuid.UUID  `json:"id"`
	CarNumber string     `json:"car_number"`
	ZoneID    uuid.UUID  `json:"zone_id"`
	SpotID    *uuid.UUID `json:"spot_id,omitempty"`
	TariffID  uuid.UUID  `json:"tariff_id"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
	Status    string     `json:"status"`
}
