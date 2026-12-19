package inspection_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gopatrold/types/inspection"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	round       func(context.Context) ([]*inspection.Inspection, []error)
	clock       *operation_clock.Clock
	mutex       sync.Mutex
	last        []*inspection.Inspection
	reached     *prometheus.Desc
	required    *prometheus.Desc
	active      *prometheus.Desc
	failed      *prometheus.Desc
	rebuilding  *prometheus.Desc
	passed      *prometheus.Desc
	temperature *prometheus.Desc
	warning     *prometheus.Desc
	spare       *prometheus.Desc
	used        *prometheus.Desc
	media       *prometheus.Desc
}
