package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ProbeSystems(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ProbeSystems,
) (*mcp.CallToolResult, error) {
	if s.feed == nil {
		return s.answer(x, not_configured.Format(constant.FeedUnset))
	}

	outcomes, e := s.feed.Probe(x, a.Host)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.ProbeResult(outcomes))
}
