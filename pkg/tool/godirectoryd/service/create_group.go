package service

import (
	"github.com/funtimecoding/soil/pkg/directory"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
	"strconv"
)

func (s *Service) CreateGroup(name string) (*group.Group, error) {
	number, e := s.nextGroupNumber()

	if e != nil {
		return nil, e
	}

	f := s.attempt(
		func() error {
			return s.directory.Add(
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

	return s.Group(name)
}
