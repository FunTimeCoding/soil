package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pair"
)

func (s *Service) Dashboard(
	x context.Context,
	identifier string,
) (*pair.Pair, error) {
	git := s.find(identifier)
	d, e := s.live(x, identifier)

	switch {
	case e == nil:
		return pair.New(identifier, git, d.Model), nil
	case !not_found.Is(e):
		return nil, e
	case git == nil:
		return nil, not_found.New(grafanaConstant.DashboardKind, identifier)
	}

	return pair.New(identifier, git, nil), nil
}
