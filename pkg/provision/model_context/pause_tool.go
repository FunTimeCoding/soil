package model_context

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func PauseTool() mcp.Tool {
	return mcp.NewTool(
		constant.PauseTool,
		mcp.WithDescription(constant.PauseToolUsage),
		mcp.WithString(
			constant.PauseReason,
			mcp.Required(),
			mcp.Description(constant.PauseReasonUsage),
		),
		mcp.WithString(
			constant.PauseEnd,
			mcp.Description(constant.PauseEndUsage),
		),
	)
}
