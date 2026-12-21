package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) CreateSnippet(
	x context.Context,
	instance string,
	name string,
	content string,
) (string, error) {
	path, e := snippetPath(name)

	if e != nil {
		return "", e
	}

	if content == "" {
		return "", validation.New("content is required")
	}

	c, e := s.shell(x, instance)

	if e != nil {
		return "", e
	}

	if f := c.WriteFile(path, []byte(content)); f != nil {
		return "", s.forgetDropped(instance, c, f)
	}

	return fmt.Sprintf("local:snippets/%s", name), nil
}
