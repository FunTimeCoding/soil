package log_tool

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerLabels() {
	s.server.AddTool(
		mcp.NewTool(
			constant.LogLabelNames,
			mcp.WithDescription(
				"List the label names Loki holds streams under. Answers the total before paging.",
			),
			mcp.WithString(
				"since",
				mcp.Description("Lookback duration (default 1h)"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of names to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of names to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.labelNames),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.LogLabelValues,
			mcp.WithDescription(
				"List the values of one log label, such as namespace or container. Answers the total before paging.",
			),
			mcp.WithString(
				soil.LabelKey,
				mcp.Required(),
				mcp.Description("Label name"),
			),
			mcp.WithString(
				"since",
				mcp.Description("Lookback duration (default 1h)"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of values to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of values to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.labelValues),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.LogSeries,
			mcp.WithDescription(
				"List the log streams a selector matches, each as its label set. Answers the total before paging.",
			),
			mcp.WithString(
				"match",
				mcp.Required(),
				mcp.Description("Stream selector, such as {container=\"bot\"}"),
			),
			mcp.WithString(
				"since",
				mcp.Description("Lookback duration (default 1h)"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of streams to return"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterOffset,
				mcp.Description("Number of streams to skip"),
			),
		),
		mcp.NewTypedToolHandler(s.series),
	)
}
