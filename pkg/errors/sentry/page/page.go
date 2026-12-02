package page

type Page[T any] struct {
	Items []T
	Next  string
}
