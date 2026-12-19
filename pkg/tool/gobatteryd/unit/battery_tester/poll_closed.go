package battery_tester

import "github.com/funtimecoding/soil/pkg/tool/gobatteryd/worker/battery_observer"

func (t *Tester) PollClosed() {
	w := t.Daemon.Workers()
	clock := w[len(w)-1].(*battery_observer.Observer)
	clock.Close()
	clock.Poll()
}
