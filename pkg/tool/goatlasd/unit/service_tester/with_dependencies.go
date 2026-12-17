package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/dependency_tester"
	"net"
)

func (t *Tester) WithDependencies(
	x context.Context,
	names map[string][]string,
	list ...*dependency.Dependency,
) *dependency_tester.Source {
	t.test.Helper()
	s := dependency_tester.New(list...)
	g := guard(
		t.test,
		constant.PrometheusPeer,
		s.Address(),
		s,
		logger.New(x),
		memory.New(),
	)
	t.Service.WithDependency(s, g).WithLookup(
		func(_ context.Context, host string) ([]string, error) {
			if a, okay := names[host]; okay {
				return a, nil
			}

			return nil, &net.DNSError{
				Err:        "no such host",
				Name:       host,
				IsNotFound: true,
			}
		},
	)

	return s
}
