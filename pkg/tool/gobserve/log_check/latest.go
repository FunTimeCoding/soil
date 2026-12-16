package log_check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func latest(
	x context.Context,
	o *option.Log,
	c face.Client,
	container string,
	namespace string,
) (time.Time, error) {
	r, e := c.GetLogs(
		x,
		&client.GetLogsParams{
			Instance: &o.Instance,
			Query:    selector(container, namespace),
			Start:    new(o.MaximumAge.String()),
			Limit:    new(1),
		},
	)

	if e != nil || len(r.Entries) == 0 {
		return time.Time{}, e
	}

	return time.Parse(time.RFC3339Nano, r.Entries[0].Time)
}
