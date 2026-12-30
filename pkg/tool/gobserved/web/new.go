package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	m *metric.Service,
	a *alert.Service,
	o *overview.Service,
	h *reader.Reader,
	n face.EventNotifier,
	i *observability_instance.Inventory,
	r face.Reporter,
) *Server {
	var instances []string
	var grafanas int

	for _, v := range i.Instances {
		if v.Prometheus != nil {
			instances = append(instances, v.Name)
		}

		if v.Grafana != nil {
			grafanas++
		}
	}

	return &Server{
		metric:       m,
		alerts:       a,
		overview:     o,
		history:      h,
		notifier:     n,
		instances:    instances,
		namedGrafana: grafanas > 1,
		reporter:     r,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemePhosphor,
				service_icon.ScreenChart,
			).
				WithStyle(
					join.Empty(
						constant.InlineStyle,
						webConstant.ChartStyle,
						webConstant.StripStyle,
					),
				).
				WithLiveEndpoint(webConstant.LivePath).
				WithItems(
					navigation_item.New(
						constant.MetricsPath,
						constant.MetricsTitle,
					),
					navigation_item.New(
						constant.HistoryPath,
						constant.HistoryTitle,
					),
				),
		),
	}
}
