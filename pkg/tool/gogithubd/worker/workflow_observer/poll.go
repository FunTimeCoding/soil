package workflow_observer

import "context"

func (o *Observer) Poll(x context.Context) {
	o.clock.Poll(x)
}
