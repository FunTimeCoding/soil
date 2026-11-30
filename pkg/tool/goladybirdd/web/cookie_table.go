package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web/cookie_page"
	"maragu.dev/gomponents"
)

func (s *Server) cookieTable() gomponents.Node {
	domains, e := s.whitelist.ProfileDomains()

	if e != nil {
		return cookie_page.Unreadable()
	}

	return cookie_page.Table(domains)
}
