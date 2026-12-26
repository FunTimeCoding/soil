package session_note

import "time"

func New(
	instance string,
	identifier int64,
	callsign string,
	postTime time.Time,
) *Note {
	return &Note{
		Instance:   instance,
		Identifier: identifier,
		Callsign:   callsign,
		PostTime:   postTime,
	}
}
