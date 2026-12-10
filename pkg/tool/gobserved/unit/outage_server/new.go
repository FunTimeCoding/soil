package outage_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
)

func New(
	t *testing.T,
	r *memory.Memory,
) *Server {
	t.Helper()

	return &Server{t: t, r: r}
}
