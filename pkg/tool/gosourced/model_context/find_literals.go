package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/concern_text"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) findLiterals(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.FindLiterals,
) (*mcp.CallToolResult, error) {
	if a.PackagePath == "" {
		return response.Fail("package_path is required")
	}

	if a.Type == "" {
		return response.Fail("type is required")
	}

	directory, e := s.resolveDirectory(x)

	if e != nil {
		return s.answer(x, e)
	}

	r, literals, f := s.pattern.FindLiterals(directory, a.PackagePath, a.Type)

	if f != nil {
		return s.answer(x, f)
	}

	if literals == nil {
		return response.Fail("%s", concern_text.Join(r.Entries))
	}

	return response.SuccessAny(literals)
}
