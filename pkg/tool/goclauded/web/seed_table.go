package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/seed_page"
	"maragu.dev/gomponents"
)

func (s *Server) seedTable(x context.Context, modified bool) (gomponents.Node, error) {
	if modified {
		recent, e := s.seeds.RecentSeeds(x)

		if e != nil {
			return nil, e
		}

		return seed_page.Recent(recent), nil
	}

	seeds, f := s.seeds.Seeds(x)

	if f != nil {
		return nil, f
	}

	return seed_page.Priority(seeds), nil
}
