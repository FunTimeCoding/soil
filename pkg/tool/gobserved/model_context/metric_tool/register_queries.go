package metric_tool

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerQueries() {
	s.server.AddTool(
		mcp.NewTool(
			constant.Query,
			mcp.WithDescription(
				"Execute an instant PromQL query against the active instance. Answers the total series before paging.",
			),
			mcp.WithString(
				generativeConstant.ParameterQuery,
				mcp.Required(),
				mcp.Description("PromQL query expression"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of series to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of series to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.query),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.QueryRange,
			mcp.WithDescription(
				"Execute a range PromQL query. Returns time series data and the total series before paging.",
			),
			mcp.WithString(
				generativeConstant.ParameterQuery,
				mcp.Required(),
				mcp.Description("PromQL query expression"),
			),
			mcp.WithString(
				constant.StartParameter,
				mcp.Required(),
				mcp.Description("Start time (RFC3339 or duration like 1h)"),
			),
			mcp.WithString(
				constant.EndParameter,
				mcp.Description("End time (RFC3339, default now)"),
			),
			mcp.WithNumber(
				"step",
				mcp.Description("Query step in seconds (default 60)"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of series to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of series to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.queryRange),
	)
}
