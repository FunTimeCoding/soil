package catalog

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"slices"
)

func (s *Service) TableSizes(
	x context.Context,
	instance string,
) (*result.Result, error) {
	names, e := s.read(x, instance, constant.TableNamesQuery)

	if e != nil {
		return nil, e
	}

	bytes, f := s.tableBytes(x, instance)

	if f != nil {
		return nil, f
	}

	var rows [][]any

	for _, n := range names.Rows {
		name := n[0].(string)
		count, g := s.rowCount(x, instance, name)

		if g != nil {
			return nil, g
		}

		rows = append(rows, []any{name, count, bytes[name]})
	}

	slices.SortStableFunc(
		rows,
		func(a, b []any) int { return cmp.Compare(b[2].(int64), a[2].(int64)) },
	)

	return result.New(constant.TableSizeColumns, rows), nil
}
