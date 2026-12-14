package process_entry

import "time"

type Entry struct {
	Identifier int32
	Parent     int32
	Name       string
	Start      time.Time
}
