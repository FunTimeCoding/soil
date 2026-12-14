package chart

import "math"

func (c *Chart) lower() float64 {
	s := c.step()

	return math.Floor(c.minimum/s) * s
}
