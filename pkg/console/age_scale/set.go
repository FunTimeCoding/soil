package age_scale

import (
	"github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/face"
)

func (c *Scale) Set(i face.AgeColorable) {
	value := i.Age().Hours() / c.largest

	for _, m := range c.mapping {
		if m.Range.ContainsLeftOpen(value) {
			if f, okay := c.assignments[m.Value]; okay {
				i.SetAgeColor(f)
			}

			break
		}
	}

	if first := c.mapping[0]; value <= first.Range.L {
		i.SetAgeColor(constant.Green)
	}

	if last := c.mapping[len(c.mapping)-1]; value >= last.Range.R {
		i.SetAgeColor(constant.Red)
	}

	if i.AgeColor() == nil {
		panic("unable to determine color")
	}
}
