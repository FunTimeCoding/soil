package log_check

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"slices"
)

func collect(
	x context.Context,
	o *option.Log,
	c face.Client,
) ([]*message.Message, error) {
	query := fmt.Sprintf("%s | json", selector(o.Container, o.Namespace))

	if o.Route != "" {
		query = fmt.Sprintf(`%s | http_route=%q`, query, o.Route)
	}

	if o.Message != "" {
		query = fmt.Sprintf(`%s | msg=%q`, query, o.Message)
	}

	if o.Message == "" {
		for _, e := range o.Exclude {
			query = fmt.Sprintf(`%s | msg!=%q`, query, e)
		}
	}

	r, e := c.GetLogs(
		x,
		&client.GetLogsParams{
			Instance: &o.Instance,
			Query:    query,
			Start:    new(o.MaximumAge.String()),
			Limit:    new(o.Limit),
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*message.Message

	for _, v := range r.Entries {
		m, f := entryMessage(v)

		if f != nil {
			return nil, f
		}

		if o.Route != "" && m.Value(webConstant.TelemetryRoute) == "" {
			continue
		}

		result = append(result, m)
	}

	slices.Reverse(result)

	return result, nil
}
