package option

import (
	"github.com/funtimecoding/soil/pkg/grafana"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New() *Grafana {
	l := locator.Environment(
		grafanaConstant.HostEnvironment,
		grafanaConstant.PortEnvironment,
		grafanaConstant.InsecureEnvironment,
	)

	return &Grafana{
		Locator: l,
		Client: func() face.GrafanaClient {
			return grafana.New(
				l,
				environment.Required(grafanaConstant.TokenEnvironment),
			)
		},
	}
}
