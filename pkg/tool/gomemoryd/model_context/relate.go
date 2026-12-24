package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) relate(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	sourceIdentifier := int64(q.GetFloat(constant.SourceIdentifier, 0))
	targetIdentifier := int64(q.GetFloat(constant.TargetIdentifier, 0))

	if sourceIdentifier == 0 || targetIdentifier == 0 {
		return response.Fail("source_id and target_id are required")
	}

	relationType := q.GetString(constant.Type, "")
	e := s.service.CreateRelation(
		x,
		sourceIdentifier,
		targetIdentifier,
		relationType,
	)

	if e != nil {
		return s.answer(x, e)
	}

	if relationType != "" {
		return response.Success(
			fmt.Sprintf(
				"Related memory %d ↔ %d (%s)",
				sourceIdentifier,
				targetIdentifier,
				relationType,
			),
		)
	}

	return response.Success(
		fmt.Sprintf(
			"Related memory %d ↔ %d",
			sourceIdentifier,
			targetIdentifier,
		),
	)
}
