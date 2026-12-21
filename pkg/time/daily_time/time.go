package daily_time

import "time"

type Time struct {
	hour     int
	minute   int
	location *time.Location
}
