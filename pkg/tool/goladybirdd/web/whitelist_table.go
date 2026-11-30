package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web/whitelist_page"
	"maragu.dev/gomponents"
)

func (s *Server) whitelistTable() gomponents.Node {
	entries, e := s.whitelist.Entries()
	errors.PanicOnError(e)

	return whitelist_page.Table(entries)
}
