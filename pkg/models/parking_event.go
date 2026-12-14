package models

import "time"

type ParkingStartedEvent struct {
	EventType string    `json:"event_type"`
	SessionID string    `json:"session_id"`
	CarNumber string    `json:"car_number"`
	ZoneID    string    `json:"zone_id"`
	TariffID  string    `json:"tariff_id"`
	StartedAt time.Time `json:"started_at"`
}
