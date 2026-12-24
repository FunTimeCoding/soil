package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web/cookie_page"
	"maragu.dev/gomponents"
)

func (s *Server) cookieTable(x context.Context) gomponents.Node {
	domains, e := s.whitelist.ProfileDomains(x)

	if e != nil {
		return cookie_page.Unreadable()
	}

	return cookie_page.Table(domains)
}
