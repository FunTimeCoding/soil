package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.instances.Register(s.server)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListDashboards,
			mcp.WithDescription(
				"List dashboards from git and Grafana side by side: whether each is in git, in Grafana, its version, who edited it last, and whether it drifted - saved last by someone other than gobserved.",
			),
		),
		mcp.NewTypedToolHandler(s.listDashboards),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetDashboard,
			mcp.WithDescription(
				"Get one dashboard: its panels as git's file declares them, and the whole model Grafana holds.",
			),
			identifier(),
		),
		mcp.NewTypedToolHandler(s.getDashboard),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetDashboardQueries,
			mcp.WithDescription(
				"Get every panel's title, kind and query on a dashboard, as Grafana holds it.",
			),
			identifier(),
		),
		mcp.NewTypedToolHandler(s.getDashboardQueries),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetDashboardExport,
			mcp.WithDescription(
				"Export a dashboard as Grafana holds it into the compact YAML format, ready for git; dropped lists what the format cannot keep, such as browser-added panels of another kind.",
			),
			identifier(),
		),
		mcp.NewTypedToolHandler(s.getDashboardExport),
	)
}
