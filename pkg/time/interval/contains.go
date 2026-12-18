package interval

import "time"

func (i *Interval) Contains(t time.Time) bool {
	return !t.Before(i.Start) && t.Before(i.End)
}
