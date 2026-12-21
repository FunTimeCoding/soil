package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/external/grafana_dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/exported"
)

func (s *Service) Export(
	x context.Context,
	identifier string,
) (*exported.Exported, error) {
	d, e := s.live(x, identifier)

	if e != nil {
		return nil, e
	}

	home, f := peer.Guarded(x, s.guard, s.client.HomeDashboard)

	if f != nil {
		return nil, f
	}

	return grafana_dashboard.Export(identifier, d.Model, home == identifier)
}
