package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/convert"
	memoryResponse "github.com/funtimecoding/soil/pkg/tool/gomemoryd/model_context/response"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) get(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	if ids := q.GetString(constant.MemoryIdentifiers, ""); ids != "" {
		return s.getMany(x, ids, q.GetBool(constant.Detail, false))
	}

	identifier := int64(q.GetFloat(constant.MemoryIdentifier, 0))

	if identifier == 0 {
		return response.Fail("memory_id or memory_ids is required")
	}

	m, e := s.service.GetMemory(x, identifier)

	if e != nil {
		return s.answer(x, e)
	}

	related, f := s.service.ListRelated(x, identifier)

	if f != nil {
		return s.answerMessage(x, f, "load relations")
	}

	var history []memory_record.Version

	if q.GetBool(constant.IncludeHistory, false) {
		history, e = s.service.GetMemoryHistory(x, identifier)

		if e != nil {
			return s.answerMessage(x, e, "load history")
		}
	}

	if q.GetBool(constant.Detail, false) {
		return response.Success(
			notation.MarshalIndent(
				memoryResponse.NewMemoryDetail(*m, related, history),
			),
		)
	}

	return response.Success(
		notation.MarshalIndent(
			memoryResponse.NewSlimMemoryDetail(
				*convert.Memory(m),
				related,
				history,
			),
		),
	)
}
