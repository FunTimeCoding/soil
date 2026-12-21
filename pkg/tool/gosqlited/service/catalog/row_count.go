package catalog

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/domain/sqlite_identifier"
)

func (s *Service) rowCount(
	x context.Context,
	instance string,
	table string,
) (int64, error) {
	v, e := s.read(
		x,
		instance,
		fmt.Sprintf(constant.RowCountQuery, sqlite_identifier.Quote(table)),
	)

	if e != nil {
		return 0, e
	}

	return v.Rows[0][0].(int64), nil
}
