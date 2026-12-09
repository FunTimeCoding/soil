package callsign_reservation

import "time"

type Reservation struct {
	Callsign   string    `gorm:"primaryKey;column:callsign"`
	ReservedAt time.Time `gorm:"column:reserved_at"`
}
