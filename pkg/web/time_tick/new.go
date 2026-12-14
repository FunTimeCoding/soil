package time_tick

import "time"

func New(
	at time.Time,
	label string,
) *Tick {
	return &Tick{At: at, Label: label}
}
