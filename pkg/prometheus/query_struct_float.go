package prometheus

import (
	"context"
	"github.com/funtimecoding/soil/pkg/floats"
	"github.com/funtimecoding/soil/pkg/prometheus/parse"
	"github.com/funtimecoding/soil/pkg/prometheus/result/generic/float"
	"time"
)

func (c *Client) QueryStructFloat(
	x context.Context,
	q string,
	fallback float64,
	t time.Time,
) (*float.Result, error) {
	v, e := c.Query(x, q, t)

	if e != nil {
		return nil, e
	}

	result := parse.Generic(v.Value)
	r := float.New()

	if len(result) == 0 {
		r.Value = fallback

		return r, nil
	}

	r.Time = result[0].Time
	r.Value = floats.ParseFallback(result[0].Value, fallback)
	r.Raw = result[0]

	return r, nil
}
