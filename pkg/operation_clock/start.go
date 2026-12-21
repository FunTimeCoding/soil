package operation_clock

import "context"

func (c *Clock) Start(x context.Context) {
	c.started.Do(func() { go c.loop(c.scope.Open(x)) })
}
