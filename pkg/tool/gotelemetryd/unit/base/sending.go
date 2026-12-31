package base

import (
	"fmt"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/getsentry/sentry-go"
	"strings"
)

func (s *Server) Sending(service string) *reporter.Reporter {
	s.t.Helper()
	s.t.Setenv(
		errorsConstant.LocatorEnvironment,
		fmt.Sprintf(
			"http://key@%s/1",
			strings.TrimPrefix(s.Served().Address(""), "http://"),
		),
	)
	result := reporter.New(service).Start()
	s.t.Cleanup(result.Close)
	s.t.Cleanup(func() { sentry.CurrentHub().BindClient(nil) })

	return result
}
