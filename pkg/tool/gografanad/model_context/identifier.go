package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func identifier() mcp.ToolOption {
	return mcp.WithString(
		generativeConstant.ParameterIdentifier,
		mcp.Required(),
		mcp.Description("Dashboard identifier, the file name without .yaml."),
	)
}
