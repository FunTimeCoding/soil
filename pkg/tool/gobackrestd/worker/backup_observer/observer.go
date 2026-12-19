package backup_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/types/summary"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	latest     func(context.Context) ([]*summary.Summary, error)
	clock      *operation_clock.Clock
	mutex      sync.Mutex
	last       []*summary.Summary
	status     *prometheus.Desc
	completion *prometheus.Desc
	size       *prometheus.Desc
	repository *prometheus.Desc
	damage     *prometheus.Desc
}
