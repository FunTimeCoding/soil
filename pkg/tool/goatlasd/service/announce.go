package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"slices"
	"time"
)

func (s *Service) Announce(
	x context.Context,
	name string,
	state string,
	since time.Time,
) error {
	if !slices.Contains(constant.PowerStates, state) {
		return validation.New(constant.PowerStateUnknownFormat, state)
	}

	g, e := s.latestIndex(x)

	if e != nil {
		return e
	}

	p, okay := g.Resolve(name)

	if !okay {
		return not_found.Format(constant.HostUnknownFormat, name)
	}

	if f := s.store.SavePowerState(
		power_state.New(p, state, since, time.Now()),
	); f != nil {
		return f
	}

	s.metric.SetPowerState(p.Name, state)
	s.metric.CountAnnouncement(p.Name, state)

	return nil
}
