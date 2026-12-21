package reply_consumer

import "context"

func (c *Consumer) loop(y context.Context) {
	defer close(c.done)

	for {
		select {
		case <-y.Done():
			return
		case r := <-c.queue:
			c.recovery.RunContext(y, func() { c.settle(c.handle(y, r)) })
		}
	}
}
