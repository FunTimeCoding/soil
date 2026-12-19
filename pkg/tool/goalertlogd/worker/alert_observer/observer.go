package alert_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
	"time"
)

type Observer struct {
	record   func(context.Context) (*outcome.Outcome, error)
	clock    *operation_clock.Clock
	logger   *logger.Logger
	alerts   prometheus.Counter
	duration prometheus.Histogram
	mutex    sync.Mutex
	last     *outcome.Outcome
	observed time.Time
	firing   *prometheus.Desc
	records  *prometheus.Desc
	lastPoll *prometheus.Desc
}
