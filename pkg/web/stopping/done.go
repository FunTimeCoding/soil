package stopping

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/stopping/stopping_key"
)

func Done(x context.Context) <-chan struct{} {
	result, _ := x.Value(stopping_key.Key{}).(<-chan struct{})

	return result
}
