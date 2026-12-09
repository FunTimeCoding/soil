package callsign_reservation

import "time"

func New(
	callsign string,
	reservedAt time.Time,
) *Reservation {
	return &Reservation{Callsign: callsign, ReservedAt: reservedAt}
}
