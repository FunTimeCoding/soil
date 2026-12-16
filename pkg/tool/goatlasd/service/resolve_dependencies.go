package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Service) resolveDependencies(
	x context.Context,
	v []*dependency.Dependency,
) error {
	g, e := s.latestGazetteer(x)

	if e != nil {
		return e
	}

	presences, f := s.store.Presences()

	if f != nil {
		return f
	}

	away := map[string]bool{}

	for _, p := range presences {
		away[p.PlaceName] = p.State != constant.PresenceAwake
	}

	for _, d := range v {
		p, okay := s.resolveDependency(x, g, d.Host)

		if !okay {
			d.Attribution = *attribution.New(nil, d.SeenAt)
			d.Resting = false

			continue
		}

		d.Attribution = *attribution.New(p, d.SeenAt)
		d.Resting = p.Rests() || away[p.Name]
	}

	return nil
}
