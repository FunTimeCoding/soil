package tunnel_tester

import (
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		t:      t,
		target: upstream_server.New(t, upstream_server.WithAnswer("alfa")),
	}
}
