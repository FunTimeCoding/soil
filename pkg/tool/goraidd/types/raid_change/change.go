package raid_change

import "time"

type Change struct {
	Identifier uint
	Name       string
	Date       time.Time
	Running    bool
	Filenames  []string
}
