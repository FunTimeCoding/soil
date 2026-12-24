package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web/whitelist_page"
	"maragu.dev/gomponents"
)

func (s *Server) whitelistTable(x context.Context) gomponents.Node {
	entries, e := s.whitelist.Entries(x)
	errors.Panic(e)

	return whitelist_page.Table(entries)
}
