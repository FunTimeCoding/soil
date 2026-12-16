package service

import "context"

func (s *Service) SaveView(
	x context.Context,
	identifier int,
	path string,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.SaveView(y, identifier, path)
		},
	)
}
