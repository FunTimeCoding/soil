package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) addOptions() []mcp.ToolOption {
	result := []mcp.ToolOption{
		mcp.WithDescription("Add a new maintenance log entry"),
		mcp.WithString(
			constant.Action,
			mcp.Required(),
			mcp.Description(
				"Brief description of what was done (e.g., 'restarted service', 'deployed v1.2.3')",
			),
		),
		mcp.WithString(
			constant.System,
			mcp.Description(
				"System identifier (node name, hostname, IP address) - optional",
			),
		),
		mcp.WithString(
			constant.Service,
			mcp.Description(
				"Service identifier (project name, deployment, application) - optional",
			),
		),
		mcp.WithString(
			constant.Description,
			mcp.Description(
				"Additional details or context about the action - optional",
			),
		),
		mcp.WithString(
			constant.Timestamp,
			mcp.Description(
				"When the event happened (RFC3339 format) - defaults to now if not provided",
			),
		),
	}

	if !s.authentication {
		result = append(
			result,
			mcp.WithString(
				constant.Actor,
				mcp.Required(),
				mcp.Description(
					"Who performed the action - sessions pass their session name, kept as a session",
				),
			),
		)
	}

	return result
}
