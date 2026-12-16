package battery_tester

import "github.com/funtimecoding/soil/pkg/tool/gobatteryd/worker"

func (t *Tester) PollClosed() {
	w := t.Daemon.Workers()
	clock := w[len(w)-1].(*worker.Worker)
	clock.Close()
	clock.Poll()
}
