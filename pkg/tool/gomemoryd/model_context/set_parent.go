package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) setParent(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	identifier := int64(q.GetFloat(constant.MemoryIdentifier, 0))

	if identifier == 0 {
		return response.Fail("memory_id is required")
	}

	if guard, g := s.guardDocumentSourced(x, identifier); guard != nil {
		return guard, g
	}

	var parentIdentifier *int64
	value := int64(q.GetFloat(constant.ParentIdentifier, 0))

	if value > 0 {
		parentIdentifier = &value
	}

	if e := s.service.SetParent(x, identifier, parentIdentifier); e != nil {
		return s.answer(x, e)
	}

	if parentIdentifier == nil {
		return response.Success(
			fmt.Sprintf("Unset parent for memory %d", identifier),
		)
	}

	return response.Success(
		fmt.Sprintf(
			"Set parent of memory %d to %d",
			identifier,
			*parentIdentifier,
		),
	)
}
