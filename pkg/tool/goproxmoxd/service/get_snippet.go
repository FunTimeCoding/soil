package service

import "context"

func (s *Service) GetSnippet(
	x context.Context,
	instance string,
	name string,
) ([]byte, error) {
	path, e := snippetPath(name)

	if e != nil {
		return nil, e
	}

	c, e := s.shell(x, instance)

	if e != nil {
		return nil, e
	}

	b, e := c.ReadFile(path)

	return b, s.forgetDropped(instance, c, e)
}
