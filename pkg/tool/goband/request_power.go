package goband

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
)

func requestPower(
	y context.Context,
	x *Context,
	operation client.PowerRequestOperation,
	force bool,
	confirmed bool,
	description string,
) {
	v := readStatus(y, x)

	if !confirmed {
		x.Terminal.EmitValue(
			describePower(v, operation, force, description),
			nil,
		)

		return
	}

	x.Terminal.EmitValue(
		x.Client.RequestPower(
			y,
			client.PowerRequest{
				Instance:  &v.Instance,
				Operation: operation,
				Force:     &force,
			},
		),
	)
}
