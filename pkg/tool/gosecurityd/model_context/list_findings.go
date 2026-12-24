package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListFindings(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListFindings,
) (*mcp.CallToolResult, error) {
	result, e := s.system.Groups(x, score_minimum.Minimum(a.Score))

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{"findings": convert.FindingGroups(result)},
	)
}
