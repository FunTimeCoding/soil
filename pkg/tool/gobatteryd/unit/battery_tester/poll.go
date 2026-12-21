package battery_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/worker/battery_observer"
)

func (t *Tester) Poll(x context.Context) {
	w := t.Daemon.Workers()
	w[len(w)-1].(*battery_observer.Observer).Poll(x)
}
