package callsign_reservation

import "time"

type Reservation struct {
	Callsign    string    `gorm:"primaryKey;column:callsign"`
	ReserveTime time.Time `gorm:"column:reserve_time"`
}
