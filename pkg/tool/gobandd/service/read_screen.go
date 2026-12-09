package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func readScreen(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.ScreenSettings(x)

	if e != nil {
		return e
	}

	v.ScreenEnabled = r.EnabledInFirmware
	v.ScreenTimeout = r.SessionTimeout

	return nil
}
