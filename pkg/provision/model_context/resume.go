package model_context

import (
	"context"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func Resume(
	c face.Control,
	r soilFace.Reporter,
) server.ToolHandlerFunc {
	return func(
		x context.Context,
		_ mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		if e := c.Resume(x); e != nil {
			return response.Answer(x, r, e)
		}

		return response.Success(constant.PauseLifted)
	}
}
