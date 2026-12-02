package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) explain(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Statement,
) (*mcp.CallToolResult, error) {
	if a.SQL == "" {
		return response.Fail("sql is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.sql.Explain(x, instance, a.SQL)

	if e != nil {
		return s.answerMessage(
			x,
			e,
			fmt.Sprintf("store error on %s: plan not explained", instance),
		)
	}

	return response.SuccessAny(v)
}
