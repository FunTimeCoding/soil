package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/web/entry_page"
	"maragu.dev/gomponents"
)

func (s *Server) recentTable(x context.Context) gomponents.Node {
	f := entry_filter.New().Limit(50)
	entries, e := s.service.Entries(x, f)
	errors.Panic(e)

	return entry_page.Table(entries)
}
