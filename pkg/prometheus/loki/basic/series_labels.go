package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/response"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (c *Client) SeriesLabels(
	x context.Context,
	match string,
	start time.Time,
	end time.Time,
) ([]map[string]string, error) {
	var r response.SeriesList

	if e := c.Get(
		x,
		c.base.Copy().Path(constant.LokiSeries).SetInteger64(
			webConstant.ParameterStart,
			start.UnixNano(),
		).SetInteger64(
			webConstant.ParameterEnd,
			end.UnixNano(),
		).Set(constant.LokiMatchParameter, match).String(),
		&r,
	); e != nil {
		return nil, e
	}

	if r.Status != constant.Success {
		return nil, unexpected.Format("loki status: %s", r.Status)
	}

	return r.Sets, nil
}
