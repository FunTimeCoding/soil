package seal_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/status"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	status    func(context.Context) (*status.Status, error)
	sealed    *prometheus.Desc
	reachable *prometheus.Desc
	clock     *operation_clock.Clock
	mutex     sync.Mutex
	isSealed  bool
	isReached bool
}
