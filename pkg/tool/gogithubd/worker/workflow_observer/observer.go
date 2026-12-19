package workflow_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gogithubd/types/run_key"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	latest func(context.Context) (map[run_key.Key]*run.Run, error)
	owner  string
	clock  *operation_clock.Clock
	mutex  sync.Mutex
	last   map[run_key.Key]*run.Run
	status *prometheus.Desc
}
