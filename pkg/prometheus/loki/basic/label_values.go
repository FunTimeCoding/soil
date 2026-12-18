package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/response"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (c *Client) LabelValues(
	x context.Context,
	start time.Time,
	end time.Time,
	label string,
) ([]string, error) {
	r := response.NewList()

	if e := c.Get(
		x,
		c.base.Copy().Path(
			"%s/%s%s",
			constant.LokiLabel,
			label,
			constant.LokiValues,
		).SetInteger64(
			webConstant.ParameterStart,
			start.Unix(),
		).SetInteger64(
			webConstant.ParameterEnd,
			end.Unix(),
		).String(),
		&r,
	); e != nil {
		return nil, e
	}

	if r.Status != constant.Success {
		return nil, unexpected.Format("loki status: %s", r.Status)
	}

	return r.Labels, nil
}
