package operation_clock

import "time"

func (c *Clock) Delay(now time.Time) time.Duration {
	if c.pace != nil {
		return c.pace()
	}

	if c.tickTime == nil {
		return c.interval
	}

	return c.tickTime.Next(now).Sub(now)
}
