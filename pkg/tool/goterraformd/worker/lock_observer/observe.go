package lock_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"time"
)

func (o *Observer) Observe(x context.Context) (*lease.Lease, error) {
	result, e := o.read(x)

	if e != nil {
		return nil, e
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = result
	o.observed = time.Now()

	return result, nil
}
