package service

import (
	"context"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/band/response"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (s *Service) Promote(
	x context.Context,
	instance string,
) (bool, error) {
	if s.netbox == nil {
		return false, not_configured.Format(
			"%s is not set",
			gonetboxdConstant.PowerIntentEnvironment,
		)
	}

	p, e := guarded(
		x,
		s,
		instance,
		func(
			y context.Context,
			c face.BandClient,
		) (*response.PowerState, error) {
			return c.PowerState(y)
		},
	)

	if e != nil {
		return false, e
	}

	if p.State != bandConstant.PowerRunning {
		return false, nil
	}

	var d client.Device

	if f := s.netboxGuard.Attempt(
		x,
		func(y context.Context) error {
			var g error
			d, g = s.netbox.GetDevice(y, instance)

			return g
		},
	); f != nil {
		return false, f
	}

	if d.Status == nil || *d.Status != gonetboxdConstant.StatusOffline {
		return false, nil
	}

	status := gonetboxdConstant.StatusActive

	if f := s.netboxGuard.Attempt(
		x,
		func(y context.Context) error {
			body := client.UpdateDeviceRequest{Status: &status}
			_, g := s.netbox.UpdateDevice(y, instance, body)

			return g
		},
	); f != nil {
		return false, f
	}

	return true, nil
}
