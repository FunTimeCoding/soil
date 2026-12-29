package raid_change

import "time"

func New(
	name string,
	date time.Time,
	running bool,
) *Change {
	return &Change{Name: name, Date: date, Running: running}
}
