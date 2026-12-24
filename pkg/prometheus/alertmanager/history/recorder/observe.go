package recorder

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"maps"
	"time"
)

func (r *Recorder) Observe(
	x context.Context,
	instance string,
	alerts []*alert.Alert,
	now time.Time,
) (*outcome.Outcome, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	fingerprints, e := r.store.UnresolvedFingerprints(x, instance)

	if e != nil {
		return nil, e
	}

	open := make(map[string]bool)

	for _, fingerprint := range fingerprints {
		open[fingerprint] = true
	}

	result := outcome.New()
	current := make(map[string]bool)

	for _, a := range alerts {
		if a.State != constant.ActiveState {
			continue
		}

		current[a.Fingerprint] = true

		if open[a.Fingerprint] {
			continue
		}

		if f := r.store.Create(
			x,
			record.Record{
				Instance:    instance,
				Fingerprint: a.Fingerprint,
				Name:        a.Name,
				Severity:    a.Severity,
				Summary:     a.Summary,
				Labels:      maps.Clone(a.Labels),
				Start:       now,
			},
		); f != nil {
			return nil, f
		}
		open[a.Fingerprint] = true
		result.Created++
	}

	for fingerprint := range open {
		if current[fingerprint] {
			continue
		}

		if g := r.store.Resolve(x, instance, fingerprint, now); g != nil {
			return nil, g
		}
	}

	var h error

	if result.Pruned, h = r.store.Prune(x, now.Add(-r.retention)); h != nil {
		return nil, h
	}

	var i error

	if result.Firing, i = r.store.UnresolvedCount(x); i != nil {
		return nil, i
	}

	var j error

	if result.Total, j = r.store.Count(x); j != nil {
		return nil, j
	}

	return result, nil
}
