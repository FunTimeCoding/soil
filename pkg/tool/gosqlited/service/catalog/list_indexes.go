package catalog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (s *Service) ListIndexes(
	x context.Context,
	instance string,
	table string,
) (*result.Result, error) {
	return s.read(x, instance, constant.ListIndexesQuery, table)
}
