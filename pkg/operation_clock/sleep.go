package operation_clock

import "time"

func (c *Clock) sleep() bool {
	select {
	case <-c.context.Done():
		return false
	case <-time.After(c.Delay(time.Now())):
		return true
	case <-c.wake:
		return true
	case <-c.wakeSignal:
		return true
	}
}
