package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) live(
	x context.Context,
	identifier string,
) (*dashboard.Dashboard, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*dashboard.Dashboard, error) {
			return s.client.Dashboard(y, identifier)
		},
	)
}
