package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) describeTable(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Table,
) (*mcp.CallToolResult, error) {
	if a.Table == "" {
		return response.Fail("table is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.catalog.DescribeTable(x, instance, a.Table)

	if e != nil {
		return s.answerMessage(
			x,
			e,
			fmt.Sprintf(
				"store error on %s: table %s not described",
				instance,
				a.Table,
			),
		)
	}

	return response.SuccessAny(v)
}
