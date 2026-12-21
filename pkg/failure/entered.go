package failure

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
)

func (f *Failure) Entered(method any) <-chan struct{} {
	name := f.ownMethod(method)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	result, held := f.held[name]

	if !held {
		errors.Panic(unexpected.Format("%s is not held", name))
	}

	return result
}
