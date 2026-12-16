package feed

func New[T any](
	records []T,
	after uint,
	more bool,
	identifier func(T) uint,
) *Page[T] {
	result := &Page[T]{Records: records, Next: after, More: more}

	if len(records) > 0 {
		result.Next = identifier(records[len(records)-1])
	}

	return result
}
