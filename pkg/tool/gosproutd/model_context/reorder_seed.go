package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/seed"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) reorderSeed(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ReorderSeed,
) (*mcp.CallToolResult, error) {
	seeds := s.service.Seeds()
	var matches []seed.Seed

	for _, v := range seeds {
		if v.Path == a.Name {
			matches = []seed.Seed{v}

			break
		}

		if v.Name == a.Name {
			matches = append(matches, v)
		}
	}

	if len(matches) == 0 {
		return response.Fail("seed not found: %s", a.Name)
	}

	if len(matches) > 1 {
		var paths []string

		for _, v := range matches {
			paths = append(paths, v.Path)
		}

		return response.Fail(
			"%s names %d seeds - give one by its path: %s",
			a.Name,
			len(matches),
			join.CommaSpace(paths),
		)
	}

	target := matches[0]
	position := int(a.Position)

	if position < 1 {
		return response.Fail("position must be at least 1")
	}

	if position > len(seeds) {
		position = len(seeds)
	}

	s.service.SetPosition(target.Identifier, position)

	return response.Success(
		fmt.Sprintf("moved %s to position %d", a.Name, position),
	)
}
