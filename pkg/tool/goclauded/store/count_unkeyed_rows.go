package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Store) CountUnkeyedRows(x context.Context) (map[string]int64, error) {
	result := map[string]int64{}

	for _, t := range constant.SessionKeyTables {
		count, e := unkeyedRows(s.database.WithContext(x), t)

		if e != nil {
			return nil, e
		}

		result[t] = count
	}

	return result, nil
}
