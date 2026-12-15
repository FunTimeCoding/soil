package history_tool

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerHistory() {
	s.server.AddTool(
		mcp.NewTool(
			constant.AlertHistory,
			mcp.WithDescription(
				"What fired and when, as gobserved recorded it from every instance's Alertmanager for 30 days: each record's instance, name, labels, start, end and whether it still fires. Without a name, the records started in the window, the last hour by default; with a name, that alert's records, newest first, narrowed to the window when one is given.",
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Description("Alert name, such as HypervisorUnreachable"),
			),
			mcp.WithString(
				constant.StartParameter,
				mcp.Description("Window start, RFC3339"),
			),
			mcp.WithString(
				constant.EndParameter,
				mcp.Description("Window end, RFC3339"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Records per page, 100 by default"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Records to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.alertHistory),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.TopAlerts,
			mcp.WithDescription(
				"The alerts that fired most often in the window, the last week by default: count, average duration, how many fire now and severity.",
			),
			mcp.WithNumber(
				constant.HistoryCount,
				mcp.Description("How many alerts, 25 by default"),
			),
			mcp.WithString(
				constant.StartParameter,
				mcp.Description("Window start, RFC3339"),
			),
			mcp.WithString(
				constant.EndParameter,
				mcp.Description("Window end, RFC3339"),
			),
		),
		mcp.NewTypedToolHandler(s.topAlerts),
	)
}
