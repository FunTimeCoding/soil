package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
	"strconv"
)

func (s *Service) CreateGroup(
	x context.Context,
	name string,
) (*group.Group, error) {
	number, e := s.nextGroupNumber(x)

	if e != nil {
		return nil, e
	}

	f := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.Add(
				y,
				directory.GroupName(s.directory.Base(), name),
				map[string][]string{
					directoryConstant.ClassAttribute: {
						directoryConstant.GroupClass,
					},
					directoryConstant.NameAttribute: {name},
					directoryConstant.GroupNumberAttribute: {
						strconv.Itoa(number),
					},
				},
			)
		},
	)

	if f != nil {
		return nil, f
	}

	return s.Group(x, name)
}
