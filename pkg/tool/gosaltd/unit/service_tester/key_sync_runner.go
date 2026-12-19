package service_tester

import (
	"github.com/funtimecoding/soil/pkg/provision/salt"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/salt/salt_server"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/worker/apply_runner"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
	"time"
)

func KeySyncRunner(
	t *testing.T,
	m *salt_server.Server,
) *apply_runner.Runner {
	t.Helper()
	host, port := upstream_server.HostPort(t, m.URL)
	_, result := New(
		t,
		WithKeySyncInterval(10*time.Millisecond),
		WithMaster(
			func() face.SaltClient {
				return salt.New(
					host,
					port,
					"alfa",
					"bravo",
					salt.WithInsecure(),
				)
			},
		),
	).Service()

	return result
}
