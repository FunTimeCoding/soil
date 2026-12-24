package deletion

import "context"

type CountTarget struct {
	Read   func(context.Context, string) (int64, error)
	Target *int64
}
