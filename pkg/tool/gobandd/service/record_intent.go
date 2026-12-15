package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/power_change"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (s *Service) recordIntent(
	x context.Context,
	instance string,
	operation string,
	c *power_change.Change,
) {
	if s.netbox == nil {
		return
	}

	status, known := constant.IntentStatus[operation]

	if !known {
		return
	}

	e := s.netboxGuard.Attempt(
		x,
		func(y context.Context) error {
			body := client.UpdateDeviceRequest{Status: &status}
			_, f := s.netbox.UpdateDevice(y, instance, body)

			return f
		},
	)

	if e == nil {
		c.Recorded = status

		return
	}

	switch {
	case unavailable.Is(e):
		c.RecordFailure = gonetboxdConstant.RecordUnreachable
	case ambiguous.Is(e):
		c.RecordFailure = gonetboxdConstant.RecordAmbiguous
	case not_found.Is(e):
		c.RecordFailure = gonetboxdConstant.RecordNotFound
	default:
		c.RecordFailure = gonetboxdConstant.RecordFailed
	}

	if classify.Reportable(e) {
		s.reporter.CaptureException(e)

		return
	}

	s.logger.Plain("%s status not recorded: %v", instance, e)
}
