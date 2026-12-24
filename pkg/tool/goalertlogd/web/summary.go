package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/web/dashboard_page"
)

func (s *Server) summary(x context.Context) []string {
	status, e := s.service.Status(x)
	errors.Panic(e)

	return dashboard_page.Summary(status, s.service.LastPoll())
}
