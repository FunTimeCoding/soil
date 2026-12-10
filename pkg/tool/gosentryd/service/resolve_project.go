package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (s *Service) resolveProject(
	x context.Context,
	slug string,
) (string, error) {
	if slug == "" {
		return "", nil
	}

	projects, e := s.Projects(x)

	if e != nil {
		return "", e
	}

	for _, p := range projects {
		if p.Slug == slug {
			return p.Identifier, nil
		}
	}

	return "", not_found.New("project", slug)
}
