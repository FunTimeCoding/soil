package paginate

func Slice[T any](
	v []T,
	limit int,
	offset int,
) []T {
	if offset >= len(v) {
		return v[len(v):]
	}

	if offset > 0 {
		v = v[offset:]
	}

	if limit > 0 && limit < len(v) {
		v = v[:limit]
	}

	return v
}
