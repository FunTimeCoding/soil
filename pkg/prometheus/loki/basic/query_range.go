package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (c *Client) QueryRange(
	x context.Context,
	q string,
	start time.Time,
	end time.Time,
	limit int,
) (*query_result.Result, error) {
	r := query.New()

	if e := c.Get(
		x,
		c.base.Copy().Path(constant.LokiQueryRange).SetInteger64(
			webConstant.ParameterStart,
			start.UnixNano(),
		).SetInteger64(
			webConstant.ParameterEnd,
			end.UnixNano(),
		).Set(
			webConstant.ParameterQuery,
			q,
		).SetInteger(
			webConstant.ParameterLimit,
			limit,
		).String(),
		&r,
	); e != nil {
		return nil, e
	}

	if r.Status != constant.Success {
		return nil, unexpected.Format("loki status: %s", r.Status)
	}

	return r.Result, nil
}
