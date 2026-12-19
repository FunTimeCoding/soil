package lock_observer

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
	"time"
)

type Observer struct {
	read     Read
	clock    *operation_clock.Clock
	mutex    sync.Mutex
	last     *lease.Lease
	observed time.Time
	locked   *prometheus.Desc
	age      *prometheus.Desc
	seen     *prometheus.Desc
}
