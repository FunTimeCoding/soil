package name_match

import (
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
)

func Exact[T any](
	rows []T,
	name string,
	rowName func(T) string,
	kind string,
) (T, error) {
	var result []T

	for _, r := range rows {
		if rowName(r) == name {
			result = append(result, r)
		}
	}

	var none T

	switch len(result) {
	case 0:
		return none, not_found.New(kind, name)
	case 1:
		return result[0], nil
	}

	return none, ambiguous.Format(constant.HeldTwiceFormat, kind, name)
}
