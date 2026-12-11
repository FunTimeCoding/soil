package probe_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Tool) Resolve(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Resolve,
) (*mcp.CallToolResult, error) {
	kind := a.Kind

	if kind == "" {
		kind = constant.KindAddress
	}

	r, e := s.probe.Resolve(x, a.Name, kind, a.Server)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(r)
}
