package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/user"
)

func (s *Service) CreateUser(
	x context.Context,
	account string,
	name string,
	surname string,
	mail string,
	password string,
) (*user.User, error) {
	attributes := map[string][]string{
		directoryConstant.ClassAttribute:   {directoryConstant.PersonClass},
		directoryConstant.AccountAttribute: {account},
		directoryConstant.NameAttribute:    {name},
		directoryConstant.SurnameAttribute: {surname},
	}

	if mail != "" {
		attributes[directoryConstant.MailAttribute] = []string{mail}
	}

	if password != "" {
		attributes[directoryConstant.PasswordAttribute] = []string{password}
	}

	if e := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.Add(
				y,
				directory.UserName(s.directory.Base(), account),
				attributes,
			)
		},
	); e != nil {
		return nil, e
	}

	return s.User(x, account)
}
