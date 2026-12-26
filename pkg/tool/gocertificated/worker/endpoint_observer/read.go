package endpoint_observer

import (
	"context"
	"slices"
	"sync"
)

func (o *Observer) read(x context.Context) ([]*reading, []error) {
	result := make([]*reading, len(o.endpoints))
	failures := make([]error, len(o.endpoints))
	var group sync.WaitGroup

	for i, p := range o.endpoints {
		group.Go(
			func() {
				c, e := o.check(x, p)
				result[i] = &reading{endpoint: p, check: c}
				failures[i] = e
			},
		)
	}

	group.Wait()

	return result, slices.DeleteFunc(
		failures,
		func(e error) bool { return e == nil },
	)
}
