package roster_entry

import "time"

func New(
	callsign string,
	identifier string,
	lastSeen time.Time,
	listed bool,
) *Entry {
	return &Entry{
		Callsign:   callsign,
		Identifier: identifier,
		LastSeen:   lastSeen,
		Listed:     listed,
	}
}
