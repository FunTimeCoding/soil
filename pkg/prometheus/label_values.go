package prometheus

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/helper"
	"github.com/funtimecoding/soil/pkg/prometheus/label_result"
	"time"
)

func (c *Client) LabelValues(
	x context.Context,
	label string,
	matches []string,
	start time.Time,
	end time.Time,
) (*label_result.Result, error) {
	v, w, n, e := c.client.LabelValues(x, label, matches, start, end)

	if e != nil {
		return nil, e
	}

	return label_result.New(helper.LabelValuesToStrings(v), w, n), nil
}
