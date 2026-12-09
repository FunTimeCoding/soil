package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(mcp.NewTool(constant.AddEntry, s.addOptions()...), s.add)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListEntries,
			mcp.WithDescription(
				"List maintenance log entries with optional filters",
			),
			mcp.WithString(
				constant.System,
				mcp.Description("Filter by system identifier"),
			),
			mcp.WithString(
				constant.Service,
				mcp.Description("Filter by service identifier"),
			),
			mcp.WithString(
				constant.Actor,
				mcp.Description(
					"Filter by who acted - a session name or a sign-on subject",
				),
			),
			mcp.WithString(
				constant.Since,
				mcp.Description("Show entries since this time (RFC3339 format)"),
			),
			mcp.WithString(
				constant.Until,
				mcp.Description("Show entries until this time (RFC3339 format)"),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description(
					"Maximum number of entries to return (default: all)",
				),
			),
		),
		s.list,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.UpdateEntry,
			mcp.WithDescription("Update an existing maintenance log entry"),
			mcp.WithNumber(
				constant.Identifier,
				mcp.Required(),
				mcp.Description("ID of the entry to update"),
			),
			mcp.WithString(
				constant.Action,
				mcp.Description("Updated action description"),
			),
			mcp.WithString(
				constant.System,
				mcp.Description("Updated system identifier"),
			),
			mcp.WithString(
				constant.Service,
				mcp.Description("Updated service identifier"),
			),
			mcp.WithString(
				constant.Description,
				mcp.Description("Updated description"),
			),
			mcp.WithString(
				constant.Timestamp,
				mcp.Description("Updated timestamp (RFC3339 format)"),
			),
		),
		s.update,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DeleteEntry,
			mcp.WithDescription("Delete a maintenance log entry"),
			mcp.WithNumber(
				constant.Identifier,
				mcp.Required(),
				mcp.Description("ID of the entry to delete"),
			),
		),
		s.delete,
	)
}
