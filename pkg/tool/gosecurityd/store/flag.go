package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
)

func (s *Store) Flag(x context.Context, subject string) (*flag.Flag, error) {
	var result flag.Flag

	if e := relational.FetchOne(
		s.database.WithContext(x).Where(
			map[string]any{constant.FlagSubjectColumn: subject},
		),
		&result,
		constant.FlagKind,
		subject,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
