package tunnel_tester

import (
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

type Tester struct {
	t      *testing.T
	target *upstream_server.Server
}
