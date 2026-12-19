package operation_clock

import "time"

func (c *Clock) Delay(now time.Time) time.Duration {
	if c.pace != nil {
		return c.pace()
	}

	if c.at == nil {
		return c.interval
	}

	return c.at.Next(now).Sub(now)
}
