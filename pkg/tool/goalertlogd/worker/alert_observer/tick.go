package alert_observer

import (
	"context"
	"time"
)

func (o *Observer) tick(x context.Context) []error {
	start := time.Now()
	defer func() { o.duration.Observe(time.Since(start).Seconds()) }()
	v, e := o.record(x)

	if e != nil {
		return []error{e}
	}

	if v.Pruned > 0 {
		o.logger.Structured("pruned records", "count", v.Pruned)
	}

	o.alerts.Add(float64(v.Created))
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = v
	o.observed = time.Now()

	return nil
}
