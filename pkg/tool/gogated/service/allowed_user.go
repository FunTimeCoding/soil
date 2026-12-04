package service

import "github.com/funtimecoding/soil/pkg/tool/gogated/model/user"

func (s *Service) AllowedUser(identifier string) (*user.User, error) {
	row, e := s.store.UserByIdentifier(identifier)

	if e != nil || row == nil {
		return nil, e
	}

	allowed, e := s.DirectoryAllows(identifier)

	if e != nil || !allowed {
		return nil, e
	}

	return row, nil
}
