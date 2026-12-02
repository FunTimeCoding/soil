package catalog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (s *Service) tableBytes(
	x context.Context,
	instance string,
) (map[string]int64, error) {
	v, e := s.read(x, instance, constant.TableBytesQuery)

	if e != nil {
		return nil, e
	}

	result := make(map[string]int64, len(v.Rows))

	for _, r := range v.Rows {
		result[r[0].(string)] = r[1].(int64)
	}

	return result, nil
}
