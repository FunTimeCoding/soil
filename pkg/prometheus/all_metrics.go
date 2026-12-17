package prometheus

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"time"
)

func (c *Client) AllMetrics(x context.Context) ([]string, error) {
	result, e := c.LabelValues(
		x,
		constant.Name,
		[]string{},
		soil.Epoch,
		time.Time{},
	)

	if e != nil {
		return nil, e
	}

	return result.Values, nil
}
