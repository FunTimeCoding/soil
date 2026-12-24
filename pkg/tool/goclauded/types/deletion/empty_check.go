package deletion

import "context"

type EmptyCheck struct {
	Count   func(context.Context, string) (int64, error)
	Message string
}
