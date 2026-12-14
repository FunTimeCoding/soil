package chart

func (c *Chart) WithFormat(f func(float64) string) *Chart {
	c.format = f

	return c
}
