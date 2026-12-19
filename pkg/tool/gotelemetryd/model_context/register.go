package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(
		mcp.NewTool(
			constant.Query,
			mcp.WithDescription(
				"Query recent usage events. Filter by tool name, surface (model_context, command_line, web_service, web), actor, and time range. Returns individual events with their detail, newest first.",
			),
			mcp.WithString(
				constant.Tool,
				mcp.Description("Filter by tool name."),
			),
			mcp.WithString(
				constant.Surface,
				mcp.Description(
					"Filter by surface: model_context, command_line, web_service, web.",
				),
			),
			mcp.WithString(
				constant.Actor,
				mcp.Description("Filter by actor name."),
			),
			mcp.WithString(
				constant.Kind,
				mcp.Description("Filter by kind: baseline or domain."),
			),
			mcp.WithString(
				constant.Start,
				mcp.Description("RFC3339 timestamp lower bound."),
			),
			mcp.WithString(
				constant.End,
				mcp.Description("RFC3339 timestamp upper bound."),
			),
			mcp.WithNumber(
				constant.Limit,
				mcp.Description("Maximum events to return. Default: 50."),
			),
		),
		s.query,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Summary,
			mcp.WithDescription(
				"Aggregated usage summary - counts per tool, optionally broken down by surface, kind or outcome, and narrowed to one tool or actor. The heatmap.",
			),
			mcp.WithString(
				constant.Tool,
				mcp.Description("Filter by tool name."),
			),
			mcp.WithString(
				constant.Actor,
				mcp.Description("Filter by actor name."),
			),
			mcp.WithString(
				constant.Start,
				mcp.Description("RFC3339 timestamp lower bound."),
			),
			mcp.WithString(
				constant.End,
				mcp.Description("RFC3339 timestamp upper bound."),
			),
			mcp.WithString(
				constant.Dimension,
				mcp.Description(
					"Dimension to group on: tool (default), surface, kind, or outcome.",
				),
			),
		),
		s.summary,
	)
}
