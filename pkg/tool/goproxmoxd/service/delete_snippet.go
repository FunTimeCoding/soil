package service

import "context"

func (s *Service) DeleteSnippet(
	x context.Context,
	instance string,
	name string,
) error {
	path, e := snippetPath(name)

	if e != nil {
		return e
	}

	c, e := s.shell(x, instance)

	if e != nil {
		return e
	}

	return s.forgetDropped(instance, c, c.RemoveFile(path))
}
