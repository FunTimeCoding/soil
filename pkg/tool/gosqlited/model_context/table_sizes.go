package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) tableSizes(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.catalog.TableSizes(x, instance)

	if e != nil {
		return s.answerMessage(
			x,
			e,
			fmt.Sprintf("store error on %s: table sizes not read", instance),
		)
	}

	return response.SuccessAny(v)
}
