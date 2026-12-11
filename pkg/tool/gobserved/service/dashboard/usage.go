package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
)

func (s *Service) Usage(
	x context.Context,
) ([]*usage.Usage, []*unresolved.Unresolved) {
	sources, e := peer.Guarded(x, s.guard, s.client.Datasources)

	if e != nil {
		return nil, []*unresolved.Unresolved{s.unreadable("", e)}
	}

	live, f := peer.Guarded(x, s.guard, s.client.Dashboards)

	if f != nil {
		return nil, []*unresolved.Unresolved{s.unreadable("", f)}
	}

	var used []*usage.Usage
	var missed []*unresolved.Unresolved

	for _, d := range live {
		model, g := s.model(x, d.Identifier)

		if g != nil {
			missed = append(missed, s.unreadable(d.Title, g))

			continue
		}

		u, m := s.reading(model, sources)
		used = append(used, u...)
		missed = append(missed, m...)
	}

	return used, missed
}
