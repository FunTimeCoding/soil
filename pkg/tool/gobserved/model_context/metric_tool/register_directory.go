package metric_tool

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerDirectory() {
	s.server.AddTool(
		mcp.NewTool(
			constant.MetricDirectory,
			mcp.WithDescription(
				"Browse metrics by scrape target. Without job: every target (job and namespace) with its metric count and how many of them a rule or a Grafana dashboard reads, and the dashboard queries no Prometheus could be told for. With job: that target's metrics, each with type, help and the rules and dashboards reading it.",
			),
			mcp.WithString(
				constant.JobParameter,
				mcp.Description("Scrape job to list the metrics of."),
			),
			mcp.WithString(
				constant.NamespaceParameter,
				mcp.Description(
					"Namespace, where one job runs in several, as grafana does.",
				),
			),
		),
		mcp.NewTypedToolHandler(s.metricDirectory),
	)
}
