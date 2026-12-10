package failure

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
)

func (f *Failure) Release(method any) {
	name := f.ownMethod(method)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	released, held := f.released[name]

	if !held {
		errors.PanicOnError(unexpected.Format("%s is not held", name))
	}

	select {
	case <-released:
	default:
		close(released)
	}
}
