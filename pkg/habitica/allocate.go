package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/constant"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
	"net/url"
)

func (c *Client) Allocate(
	x context.Context,
	stat string,
) (*statistic.Statistic, error) {
	var result *statistic.Statistic
	e := c.basic.Rejecting().Post(
		x,
		"/user/allocate",
		url.Values{constant.StatParameter: {stat}},
		nil,
		&result,
	)

	return result, e
}
