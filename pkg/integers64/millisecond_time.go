package integers64

import "time"

func MillisecondTime(i int64) time.Time {
	return time.Unix(i/1000, 0).UTC()
}
