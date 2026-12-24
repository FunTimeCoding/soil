package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) update(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	identifier, e := q.RequireFloat(constant.MemoryIdentifier)

	if e != nil {
		return response.Fail("memory_id is required")
	}

	existing, f := s.service.GetMemory(x, int64(identifier))

	if f != nil {
		return s.answer(x, f)
	}

	o := save_option.New()
	o.Name = textOr(q, constant.MemoryName, existing.Name)
	o.Content = textOr(q, constant.Content, existing.Content)
	o.Description = textOr(q, constant.Description, existing.Description)
	o.Source = q.GetString(constant.Source, "")
	o.Base = baseChange(q)
	m, rewritten, h := s.service.EditMemory(x, int64(identifier), o)

	if h != nil {
		return s.answer(x, h)
	}

	return response.Success(
		s.appendReferences(
			x,
			appendRewritten(
				fmt.Sprintf("Updated memory %d", m.Identifier),
				rewritten,
			),
			m,
		),
	)
}
