package operation_clock

import (
	"context"
	"time"
)

func (c *Clock) sleep(y context.Context) bool {
	select {
	case <-y.Done():
		return false
	case <-time.After(c.Delay(time.Now())):
		return true
	case <-c.wake:
		return true
	case <-c.wakeSignal:
		return true
	}
}
