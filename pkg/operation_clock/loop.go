package operation_clock

import "context"

func (c *Clock) loop(y context.Context) {
	defer close(c.finished)
	poll := func() { c.Poll(y) }

	if c.tickTime == nil && !c.delayed {
		c.drain()
		c.recovery.RunContext(y, poll)
	}

	for !c.once && c.sleep(y) {
		c.recovery.RunContext(y, poll)
	}
}
