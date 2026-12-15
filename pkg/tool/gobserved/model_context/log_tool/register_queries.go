package log_tool

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerQueries() {
	s.server.AddTool(
		mcp.NewTool(
			constant.QueryLogs,
			mcp.WithDescription(
				"Read log lines from Loki with a LogQL selector and pipeline, such as {container=\"bot\"} | json | http_route=\"/sentry\". Newest first; structured lines answer their fields. limited says the limit cut the answer.",
			),
			mcp.WithString(
				generativeConstant.ParameterQuery,
				mcp.Required(),
				mcp.Description("LogQL log query"),
			),
			mcp.WithString(
				constant.StartParameter,
				mcp.Description(
					"Start time (RFC3339 or a duration back like 1h, default 1h)",
				),
			),
			mcp.WithString(
				constant.EndParameter,
				mcp.Description(
					"End time (RFC3339 or a duration back, default now)",
				),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description(
					"Maximum number of lines (default 100, at most 5000)",
				),
			),
		),
		mcp.NewTypedToolHandler(s.logs),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.QueryLogMetric,
			mcp.WithDescription(
				"Evaluate a LogQL metric query now, such as sum by (namespace) (count_over_time({namespace=~\".+\"}[1h])) - counts and rates over logs. Answers the samples and their total before paging.",
			),
			mcp.WithString(
				generativeConstant.ParameterQuery,
				mcp.Required(),
				mcp.Description("LogQL metric query"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of samples to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of samples to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.metric),
	)
}
