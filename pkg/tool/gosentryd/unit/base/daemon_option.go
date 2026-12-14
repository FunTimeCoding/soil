package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/face"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/option"
)

func (s *Server) daemonOption() *option.Server {
	result := option.New()
	result.Organization = "test"
	result.Host = "sentry.test"
	result.Source = func() face.SentryClient { return s.Source }

	return result
}
