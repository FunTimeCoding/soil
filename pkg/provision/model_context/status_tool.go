package model_context

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func StatusTool() mcp.Tool {
	return mcp.NewTool(
		constant.StatusTool,
		mcp.WithDescription(constant.StatusToolUsage),
	)
}
