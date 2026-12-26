package option

import (
	"github.com/funtimecoding/soil/pkg/grafana"
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func BuildGrafana(i *observability_instance.Instance) face.GrafanaClient {
	return grafana.New(
		locator.NewEndpoint(i.Grafana.Host, i.Grafana.Port, i.Grafana.Secure),
		i.Grafana.Token,
	)
}
