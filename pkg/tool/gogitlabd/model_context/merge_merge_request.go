package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) MergeMergeRequest(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.MergeMergeRequest,
) (*mcp.CallToolResult, error) {
	if a.Project == "" {
		return response.Fail("project is required")
	}

	if a.MergeRequest == 0 {
		return response.Fail("merge_request is required")
	}

	if a.Sha == "" {
		return response.Fail("sha is required")
	}

	instance, project, e := s.resolveProject(x, a.Project)

	if e != nil {
		return s.answerMessage(x, e, "")
	}

	v, f := s.service.MergeMergeRequest(
		x,
		instance,
		project,
		a.MergeRequest,
		a.Sha,
	)

	if f != nil {
		return s.answerMessage(x, f, "")
	}

	return response.SuccessAny(v)
}
