package record

import "time"

type SquadMember struct {
	Filename   string
	Timestamp  time.Time
	DurationMS int
	Account    string
	Name       string
	Commander  bool
}
