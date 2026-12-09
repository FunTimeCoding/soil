package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func readConsent(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.Consent(x)

	if e != nil {
		return e
	}

	v.Consent = band.ConsentName(r.Required)

	return nil
}
