package service

import (
	"context"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/group"
)

func (s *Service) Groups() ([]*group.Group, error) {
	found, e := peer.Guarded(
		context.Background(),
		s.guard,
		func(context.Context) ([]*search_record.Record, error) {
			return s.directory.Search(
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
