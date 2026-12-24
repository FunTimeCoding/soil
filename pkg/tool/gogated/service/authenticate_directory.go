package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory/types/entry"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) authenticateDirectory(
	x context.Context,
	account string,
	password string,
) (*user.User, error) {
	found, e := peer.Guarded(
		x,
		s.directoryGuard,
		func(y context.Context) (*entry.Entry, error) {
			return s.directory.Authenticate(y, account, password)
		},
	)

	if e != nil {
		if validation.Is(e) || not_found.Is(e) {
			return nil, nil
		}

		return nil, e
	}

	member, e := s.inGroup(x, found.Account)

	if e != nil {
		return nil, e
	}

	if !member {
		return nil, nil
	}

	row, e := s.store.User(x, user_query.New().Directory(found.Unique))

	if e != nil {
		return nil, e
	}

	if row != nil {
		return row, s.store.RefreshDirectoryUser(
			x,
			row,
			found.Account,
			found.Mail,
			found.Name,
		)
	}

	existing, e := s.store.User(x, user_query.New().Mail(found.Mail))

	if e != nil {
		return nil, e
	}

	if existing != nil {
		return nil, conflict.Exists(constant.SourceLocal, found.Mail)
	}

	return s.store.CreateDirectoryUser(
		x,
		found.Unique,
		found.Account,
		found.Mail,
		found.Name,
	)
}
