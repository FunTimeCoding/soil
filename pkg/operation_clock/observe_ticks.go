package operation_clock

import "time"

func (c *Clock) ObserveTicks(observe func(time.Duration)) {
	c.observe.Store(&observe)
}
