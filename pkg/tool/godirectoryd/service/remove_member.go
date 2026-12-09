package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
	"slices"
)

func (s *Service) RemoveMember(
	x context.Context,
	name string,
	account string,
) (*group.Group, error) {
	current, e := s.Group(x, name)

	if e != nil {
		return nil, e
	}

	if !slices.Contains(current.Member, account) {
		return nil, not_found.New(directoryConstant.MemberAttribute, account)
	}

	remaining := slices.DeleteFunc(
		slices.Clone(current.Member),
		func(m string) bool { return m == account },
	)
	f := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.Modify(
				y,
				directory.GroupName(s.directory.Base(), name),
				map[string][]string{
					directoryConstant.MemberAttribute: remaining,
				},
			)
		},
	)

	if f != nil {
		return nil, f
	}

	return s.Group(x, name)
}
