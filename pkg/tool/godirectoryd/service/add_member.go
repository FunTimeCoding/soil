package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
	"slices"
)

func (s *Service) AddMember(
	x context.Context,
	name string,
	account string,
) (*group.Group, error) {
	current, e := s.Group(x, name)

	if e != nil {
		return nil, e
	}

	if _, f := s.User(x, account); f != nil {
		return nil, f
	}

	if slices.Contains(current.Member, account) {
		return nil, conflict.Exists(directoryConstant.MemberAttribute, account)
	}

	g := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.Modify(
				y,
				directory.GroupName(s.directory.Base(), name),
				map[string][]string{
					directoryConstant.MemberAttribute: append(
						current.Member,
						account,
					),
				},
			)
		},
	)

	if g != nil {
		return nil, g
	}

	return s.Group(x, name)
}
