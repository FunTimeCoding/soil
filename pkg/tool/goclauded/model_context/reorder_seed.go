package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) reorderSeed(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ReorderSeed,
) (*mcp.CallToolResult, error) {
	seeds, e := s.seeds.Seeds(x)

	if e != nil {
		return response.Answer(x, s.reporter, e)
	}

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

	if f := s.seeds.SetPosition(x, target.Identifier, position); f != nil {
		return response.Answer(x, s.reporter, f)
	}

	return response.Success(
		fmt.Sprintf("moved %s to position %d", a.Name, position),
	)
}
