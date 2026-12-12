package netbox

import "context"

func resolveIdentifiers[T any](
	x context.Context,
	names []string,
	lookup func(context.Context, string) (T, error),
	identifier func(T) int64,
) ([]int64, error) {
	result := []int64{}

	for _, n := range names {
		v, e := lookup(x, n)

		if e != nil {
			return nil, e
		}

		result = append(result, identifier(v))
	}

	return result, nil
}
