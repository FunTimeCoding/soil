package inspection_observer

import "context"

func (o *Observer) Start(x context.Context) {
	o.clock.Start(x)
}
