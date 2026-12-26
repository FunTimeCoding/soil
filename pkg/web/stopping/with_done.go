package stopping

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/stopping/stopping_key"
)

func WithDone(
	x context.Context,
	done <-chan struct{},
) context.Context {
	return context.WithValue(x, stopping_key.Key{}, done)
}
