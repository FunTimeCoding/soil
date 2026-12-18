package main

import (
	"context"
	grafana "github.com/funtimecoding/soil/pkg/grafana/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/example"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/example/notify"
	prometheus "github.com/funtimecoding/soil/pkg/prometheus/example"
	loki "github.com/funtimecoding/soil/pkg/prometheus/loki/example"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			loki.QueryRange(x)

			if false {
				example.Alert(x)
				example.Create(x)
				example.DeleteSilence(x)
				notify.Notify(x)
				example.SetSilence(x)
				example.Silence(x)
				example.Status(x)
				grafana.Read(x)
				loki.Label(x)
				loki.Query(x)
				loki.Series(x)
				loki.Statistic(x)
				loki.Write(x)
				prometheus.Label(x)
				prometheus.LabelName(x)
				prometheus.Meta(x)
				prometheus.Metric(x)
				prometheus.Query(x)
				prometheus.Rule(x)
				prometheus.Series(x)
				prometheus.Status(x)
				prometheus.Target(x)
			}
		},
	)
}
