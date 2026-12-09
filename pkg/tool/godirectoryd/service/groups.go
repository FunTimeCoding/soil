package service

import (
	"context"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
)

func (s *Service) Groups(x context.Context) ([]*group.Group, error) {
	found, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*search_record.Record, error) {
			return s.directory.Search(
				y,
				directoryConstant.GroupFilter,
				[]string{
					directoryConstant.NameAttribute,
					directoryConstant.GroupNumberAttribute,
					directoryConstant.MemberAttribute,
				},
			)
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*group.Group

	for _, record := range found {
		result = append(
			result,
			group.New(
				first(record, directoryConstant.NameAttribute),
				groupNumber(record),
				record.Attributes[directoryConstant.MemberAttribute],
				record.DistinguishedName,
			),
		)
	}

	return result, nil
}
