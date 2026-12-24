package success_collector

func (c *Collector) Close() {
	c.scope.Cancel()
}
