package service

import "github.com/funtimecoding/soil/pkg/directory"

func (s *Service) SetPassword(
	account string,
	password string,
) error {
	return s.attempt(
		func() error {
			return s.directory.SetPassword(
				directory.UserName(s.directory.Base(), account),
				password,
			)
		},
	)
}
