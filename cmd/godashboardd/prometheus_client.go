package main

import (
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
)

func prometheusClient(b *board_definition.Definition) func() face.PrometheusClient {
	return func() face.PrometheusClient {
		return prometheus.New(
			b.Connection.Prometheus.Host,
			b.Connection.Prometheus.Port,
			b.Connection.Prometheus.Secure,
			"",
			"",
		)
	}
}
