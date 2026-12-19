package operation_clock

func (c *Clock) WithDelayedStart() *Clock {
	c.delayed = true

	return c
}
