package grafana_tester

import (
	"github.com/funtimecoding/soil/pkg/grafana"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
)

func (o *Tester) Client(server string) *grafana.Client {
	o.t.Helper()
	host, port := upstream_server.HostPort(o.t, server)

	return grafana.New(
		locator.New(host).Port(port).Insecure(),
		constant.FixtureToken,
	)
}
