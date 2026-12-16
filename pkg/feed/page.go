package feed

type Page[T any] struct {
	Records []T
	Next    uint
	More    bool
}
