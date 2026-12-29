package metric

import (
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (m *Metric) Mount(g *guard.Mux) {
	g.OpenMount(webConstant.MetricsPath, m.Exporter())

	if m.concerns != nil {
		g.Open(route.Get(serviceConcernConstant.Path), m.serveConcerns)
	}
}
