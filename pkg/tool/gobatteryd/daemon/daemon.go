package daemon

import (
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/target"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/worker/battery_observer"
)

type Daemon struct {
	targets  []*target.Target
	observer *battery_observer.Observer
}
