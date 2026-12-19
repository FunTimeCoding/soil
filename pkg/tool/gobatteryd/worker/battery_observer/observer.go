package battery_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/poll"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	read        func(context.Context) *poll.Poll
	clock       *operation_clock.Clock
	mutex       sync.Mutex
	last        *poll.Poll
	measures    map[string]*prometheus.Desc
	status      *prometheus.Desc
	information *prometheus.Desc
	attached    *prometheus.Desc
	driver      *prometheus.Desc
	reachable   *prometheus.Desc
}
