package hypervisor_observer

import "github.com/funtimecoding/soil/pkg/face"

func (o *Observer) Ticker() face.Ticker {
	return o.clock
}
