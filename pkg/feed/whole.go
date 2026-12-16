package feed

func Whole[T any](records []T) *Page[T] {
	return &Page[T]{Records: records}
}
