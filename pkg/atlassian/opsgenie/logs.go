package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/logs"
)

func (c *Client) Logs(x context.Context, marker string) []logs.Log {
	r, e := c.userClient.Log.ListLogFiles(
		x,
		&logs.ListLogFilesRequest{Marker: marker},
	)
	errors.PanicOnError(e)

	return r.Logs
}
