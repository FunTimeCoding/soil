package dependency_collector

import "context"

func (c *Collector) Start(x context.Context) {
	c.scope.Open(x)
}
