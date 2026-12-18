package model_context

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func ResumeTool() mcp.Tool {
	return mcp.NewTool(
		constant.ResumeTool,
		mcp.WithDescription(constant.ResumeToolUsage),
	)
}
