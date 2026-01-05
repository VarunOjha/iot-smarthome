package models

import "time"

type Device struct {
	DeviceID string    `json:"device_id"`
	Kind     string    `json:"kind"`
	Name     string    `json:"name"`
	Created  time.Time `json:"created_at"`
}
