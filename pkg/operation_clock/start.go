package operation_clock

func (c *Clock) Start() {
	c.started.Do(
		func() {
			go func() {
				defer close(c.finished)

				if c.at == nil && !c.delayed {
					c.drain()
					c.recovery.Run(c.Poll)
				}

				for !c.once && c.sleep() {
					c.recovery.Run(c.Poll)
				}
			}()
		},
	)
}
