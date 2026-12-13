package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"
	"slices"
	"time"
)

func (s *Service) Announce(
	x context.Context,
	name string,
	state string,
	since time.Time,
) error {
	if !slices.Contains(constant.PresenceStates, state) {
		return validation.New(constant.PresenceStateFormat, state)
	}

	g, e := s.latestGazetteer(x)

	if e != nil {
		return e
	}

	p, okay := g.Resolve(name)

	if !okay {
		return not_found.Format(constant.PlaceUnknownFormat, name)
	}

	if f := s.store.SavePresence(
		presence.New(p, state, since, time.Now()),
	); f != nil {
		return f
	}

	s.metric.SetPresence(p.Name, state)
	s.metric.CountAnnouncement(p.Name, state)

	return nil
}
