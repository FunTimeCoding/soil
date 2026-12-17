package prometheus

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"time"
)

func (c *Client) AllLabels(x context.Context) ([]string, error) {
	result, e := c.LabelNames(x, []string{}, soil.Epoch, time.Time{})

	if e != nil {
		return nil, e
	}

	return result.Values, nil
}
