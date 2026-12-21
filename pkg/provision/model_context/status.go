package model_context

import (
	"context"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func Status(
	c face.Control,
	r soilFace.Reporter,
) server.ToolHandlerFunc {
	return func(
		x context.Context,
		_ mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		s, e := c.Status(x)

		if e != nil {
			return response.Answer(x, r, e)
		}

		return response.SuccessAny(NewStatusSummary(s))
	}
}
