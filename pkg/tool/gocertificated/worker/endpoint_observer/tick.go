package endpoint_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (o *Observer) tick(x context.Context) []error {
	var result []error
	endpoints, e := o.list(x)

	if e == nil {
		o.endpoints = endpoints
	} else if !unavailable.Is(e) {
		result = append(result, e)
	}

	readings, failures := o.read(x)
	result = append(result, failures...)

	if len(failures) > 0 || x.Err() != nil {
		return result
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.readings = readings

	return result
}
