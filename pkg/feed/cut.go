package feed

func Cut[T any](
	records []T,
	after uint,
	limit int,
	identifier func(T) uint,
) *Page[T] {
	if len(records) > limit {
		return New(records[:limit], after, true, identifier)
	}

	return New(records, after, false, identifier)
}
