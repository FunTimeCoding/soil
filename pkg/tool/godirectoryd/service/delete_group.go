package service

import "github.com/funtimecoding/soil/pkg/directory"

func (s *Service) DeleteGroup(name string) error {
	return s.attempt(
		func() error {
			return s.directory.Delete(
				directory.GroupName(s.directory.Base(), name),
			)
		},
	)
}
