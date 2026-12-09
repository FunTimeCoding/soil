package service

import (
	"context"
	directoryConstant "github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/types/search_record"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/types/user"
)

func (s *Service) Users(x context.Context) ([]*user.User, error) {
	found, e := peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*search_record.Record, error) {
			return s.directory.Search(
				y,
				directoryConstant.PersonFilter,
				[]string{
					directoryConstant.AccountAttribute,
					directoryConstant.NameAttribute,
					directoryConstant.SurnameAttribute,
					directoryConstant.MailAttribute,
					directoryConstant.UniqueAttribute,
				},
			)
		},
	)

	if e != nil {
		return nil, e
	}

	var result []*user.User

	for _, record := range found {
		result = append(
			result,
			user.New(
				first(record, directoryConstant.AccountAttribute),
				first(record, directoryConstant.NameAttribute),
				first(record, directoryConstant.SurnameAttribute),
				first(record, directoryConstant.MailAttribute),
				first(record, directoryConstant.UniqueAttribute),
				record.DistinguishedName,
			),
		)
	}

	return result, nil
}
