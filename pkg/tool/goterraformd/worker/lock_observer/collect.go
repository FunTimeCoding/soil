package lock_observer

import (
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/types/lock_detail"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	if o.observed.IsZero() {
		return
	}

	locked := 0.0

	if o.last != nil && o.last.Held() {
		locked = 1
	}

	age := 0.0

	if d := lock_detail.New(o.last); d != nil {
		age = time.Since(d.Created).Seconds()
	}

	m <- gauge(o.locked, locked)
	m <- gauge(o.age, age)
	m <- gauge(o.seen, float64(o.observed.Unix()))
}
