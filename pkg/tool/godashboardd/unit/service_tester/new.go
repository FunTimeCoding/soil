package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	concernMock "github.com/funtimecoding/soil/pkg/service_concern/concern_client/mock_client"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{
		Prometheus: mock_client.New(),
		Concern:    concernMock.New(),
		Reporter:   memory.New(),
		board:      FixtureBoard(),
		litePath:   filepath.Join(t.TempDir(), "godashboardd.db"),
		t:          t,
	}

	for _, f := range o {
		f(result)
	}

	return result
}
