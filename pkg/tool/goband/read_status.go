package goband

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
)

func readStatus(x *Context) *client.Status {
	result, e := x.Client.GetStatus(
		context.Background(),
		&client.GetStatusParams{Instance: &x.Instance},
	)

	if e != nil {
		x.Terminal.Exitln(e)
	}

	return result
}
