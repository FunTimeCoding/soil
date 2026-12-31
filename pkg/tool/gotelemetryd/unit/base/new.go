package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/prometheus/client_golang/prometheus"
	"path/filepath"
	"testing"
	"time"
)

func New(
	t *testing.T,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{
		Reporter: memory.New(),
		Registry: prometheus.NewRegistry(),
		clock:    time.Now,
		litePath: filepath.Join(t.TempDir(), "gotelemetryd.db"),
		t:        t,
	}

	for _, f := range o {
		f(result)
	}

	return result
}
