package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band"
	"github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/power_change"
)

func (s *Service) Power(
	x context.Context,
	instance string,
	operation string,
	force bool,
) (*power_change.Change, error) {
	w := context.WithoutCancel(x)
	result, e := guarded(
		w,
		s,
		instance,
		func(
			y context.Context,
			c face.BandClient,
		) (*power_change.Change, error) {
			p, f := c.PowerState(y)

			if f != nil {
				return nil, f
			}

			state, g := Decide(operation, force, p.Available)

			if g != nil {
				return nil, g
			}

			if h := c.RequestPowerState(y, state); h != nil {
				return nil, h
			}

			return power_change.New(
				band.PowerStateName(p.State),
				band.PowerStateName(state),
			), nil
		},
	)

	if e != nil {
		return nil, e
	}

	s.recordIntent(w, instance, operation, result)

	return result, nil
}
