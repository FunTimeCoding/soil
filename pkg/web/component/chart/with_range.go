package chart

func (c *Chart) WithRange(
	minimum float64,
	maximum float64,
) *Chart {
	c.minimum = minimum
	c.maximum = maximum

	return c
}
