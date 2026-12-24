package prometheus

import (
	"context"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/prometheus/parse"
	"time"
)

func (c *Client) QueryIntegers(
	x context.Context,
	q string,
	t time.Time,
) (map[string]int, error) {
	result := make(map[string]int)
	v, e := c.Query(x, q, t)

	if e != nil {
		return nil, e
	}

	for _, r := range parse.Generic(v.Value) {
		value, f := integers.Parse(r.Value)

		if f != nil {
			return nil, f
		}

		result[r.Metric] = value
	}

	return result, nil
}
