package operation_clock

import "time"

func (c *Clock) WithPace(pace func() time.Duration) *Clock {
	c.pace = pace

	return c
}
