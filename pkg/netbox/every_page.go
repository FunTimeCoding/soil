package netbox

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func everyPage[T any](
	read func(limit int32, offset int32) ([]T, bool, error),
) ([]T, error) {
	var result []T
	var offset int32

	for {
		rows, more, e := read(constant.PageLimit, offset)

		if e != nil {
			return nil, e
		}

		result = append(result, rows...)

		if !more || len(rows) == 0 {
			return result, nil
		}

		offset += int32(len(rows))
	}
}
