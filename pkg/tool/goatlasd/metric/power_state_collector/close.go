package power_state_collector

func (c *Collector) Close() {
	c.scope.Cancel()
}
