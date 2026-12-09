package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func readRedirection(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.Redirection(x)

	if e != nil {
		return e
	}

	v.Listener = r.ListenerEnabled
	v.Redirection = band.RedirectionStateName(r.EnabledState)

	return nil
}
