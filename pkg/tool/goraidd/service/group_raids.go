package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/domain/raid_comparison"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/domain/raid_split"
)

func (s *Service) GroupRaids(x context.Context) []error {
	if s.firstRaidDay.IsZero() {
		return nil
	}

	squads, e := s.store.SquadFights(x, s.firstRaidDay)

	if e != nil {
		return []error{e}
	}

	fights, f := s.store.GroupableFights(x, s.firstRaidDay)

	if f != nil {
		return []error{f}
	}

	raids, g := s.store.AutomaticRaids(x, s.firstRaidDay)

	if g != nil {
		return []error{g}
	}

	p := raid_comparison.Plan(
		raid_split.Split(squads),
		fights,
		raids,
		s.clock(),
	)

	if p.Empty() {
		return nil
	}

	if h := s.store.ApplyRaidPlan(x, p); h != nil {
		return []error{h}
	}

	s.signalReport()

	for _, c := range p.Changes {
		s.logger.Structured(
			"raid_grouped",
			"raid",
			c.Identifier,
			"name",
			c.Name,
			"fights",
			len(c.Filenames),
			"running",
			c.Running,
		)
	}

	return nil
}
