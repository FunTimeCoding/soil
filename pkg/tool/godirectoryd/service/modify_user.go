package service

import (
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/user"
)

func (s *Service) ModifyUser(
	account string,
	name string,
	surname string,
	mail string,
) (*user.User, error) {
	attributes := map[string][]string{}

	if name != "" {
		attributes[directoryConstant.NameAttribute] = []string{name}
	}

	if surname != "" {
		attributes[directoryConstant.SurnameAttribute] = []string{surname}
	}

	if mail != "" {
		attributes[directoryConstant.MailAttribute] = []string{mail}
	}

	if len(attributes) == 0 {
		return s.User(account)
	}

	if e := s.attempt(
		func() error {
			return s.directory.Modify(
				directory.UserName(s.directory.Base(), account),
				attributes,
			)
		},
	); e != nil {
		return nil, e
	}

	return s.User(account)
}
