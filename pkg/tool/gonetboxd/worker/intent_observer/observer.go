package intent_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/intent"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Observer struct {
	intents func(context.Context) ([]*intent.Intent, error)
	clock   *operation_clock.Clock
	mutex   sync.Mutex
	last    []*intent.Intent
	status  *prometheus.Desc
}
