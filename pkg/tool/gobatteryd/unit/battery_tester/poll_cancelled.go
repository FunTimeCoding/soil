package battery_tester

import "context"

func (t *Tester) PollCancelled(x context.Context) {
	y, cancel := context.WithCancel(x)
	cancel()
	t.Poll(y)
}
