package interval

import "time"

func (i *Interval) Duration() time.Duration {
	return i.End.Sub(i.Start)
}
