package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (c *Client) Statistic(x context.Context, query string) (string, error) {
	now := time.Now()
	oneWeekAgo := now.AddDate(0, 0, -7)

	return c.Text(
		x,
		c.base.Copy().Path(constant.LokiStatistic).SetInteger64(
			webConstant.ParameterStart,
			oneWeekAgo.UnixNano(),
		).SetInteger64(
			webConstant.ParameterEnd,
			now.UnixNano(),
		).Set(webConstant.ParameterQuery, query).String(),
	)
}
