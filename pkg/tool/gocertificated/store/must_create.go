package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Store) MustCreate(x context.Context, r record.Record) {
	errors.Panic(s.Create(x, r))
}
