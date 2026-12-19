package callsign_reservation

import "time"

func New(
	callsign string,
	reserveTime time.Time,
) *Reservation {
	return &Reservation{Callsign: callsign, ReserveTime: reserveTime}
}
