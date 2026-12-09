package failure

import (
	"context"
	"github.com/funtimecoding/soil/pkg/runtime"
)

func (f *Failure) Wait(x context.Context) error {
	name := runtime.CallerName(1)
	f.mutex.Lock()
	entered, held := f.held[name]

	if !held {
		defer f.mutex.Unlock()

		return f.errors[name]
	}

	select {
	case <-entered:
	default:
		close(entered)
	}

	f.mutex.Unlock()
	<-x.Done()

	return x.Err()
}
