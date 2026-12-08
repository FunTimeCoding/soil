package service

import "github.com/funtimecoding/soil/pkg/directory"

func (s *Service) DeleteUser(account string) error {
	return s.attempt(
		func() error {
			return s.directory.Delete(
				directory.UserName(s.directory.Base(), account),
			)
		},
	)
}
