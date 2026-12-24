package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) MustAuthority(x context.Context, name string) *record.Record {
	result, e := s.Authority(x, name)
	errors.Panic(e)

	return result
}
