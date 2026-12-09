package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/status"
)

func readSetup(
	x context.Context,
	c face.BandClient,
	v *status.Status,
) error {
	r, e := c.Setup(x)

	if e != nil {
		return e
	}

	v.Provisioning = band.SetupStateName(r.ProvisioningState)

	return nil
}
