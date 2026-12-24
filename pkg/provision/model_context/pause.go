package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"time"
)

func Pause(
	c face.Control,
	r soilFace.Reporter,
) server.ToolHandlerFunc {
	return func(
		x context.Context,
		q mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		var end *time.Time

		if v := q.GetString(constant.PauseEnd, ""); v != "" {
			t, e := time.Parse(time.RFC3339, v)

			if e != nil {
				return response.Answer(
					x,
					r,
					validation.New(constant.PauseEndInvalid, v),
				)
			}

			end = &t
		}

		p, e := c.Pause(x, q.GetString(constant.PauseReason, ""), end)

		if e != nil {
			return response.Answer(x, r, e)
		}

		return response.SuccessAny(NewPauseSummary(p))
	}
}
