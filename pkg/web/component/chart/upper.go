package chart

import "math"

func (c *Chart) upper() float64 {
	s := c.step()

	return math.Ceil(c.maximum/s) * s
}
