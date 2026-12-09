package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func readScreenService(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.ScreenService(x)

	if e != nil {
		return e
	}

	v.ScreenService = band.ScreenServiceStateName(r.EnabledState)

	return nil
}
