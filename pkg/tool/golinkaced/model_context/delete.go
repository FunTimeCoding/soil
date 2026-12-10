package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) Delete(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Delete,
) (*mcp.CallToolResult, error) {
	var e error

	switch a.Type {
	case "link":
		e = s.service.DeleteLink(x, a.Identifier)
	case "list":
		e = s.service.DeleteList(x, a.Identifier)
	case "tag":
		e = s.service.DeleteTag(x, a.Identifier)
	case "note":
		e = s.service.DeleteNote(x, a.Identifier)
	case "branch":
		e = s.service.DeleteBranch(x, a.Identifier)
	default:
		return response.Fail("unknown type: %s", a.Type)
	}

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"type":       a.Type,
			"identifier": a.Identifier,
			"deleted":    true,
		},
	)
}
