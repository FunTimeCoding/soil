package source_observer

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
)

func (o *Observer) record(u *outcome.Outcome) error {
	o.metric.ObserveCollect(u.Source, u.Took)
	o.metric.CountFailure(u.Source, u.Error != nil)

	switch {
	case unavailable.Is(u.Error):
		o.logger.Plain(constant.SourceAwayFormat, u.Source, u.Error)

		return nil
	case u.Error != nil:
		return u.Error
	case u.Leases:
		o.metric.CountSweptLeases(u.Source, u.Swept)
		o.mutex.Lock()
		defer o.mutex.Unlock()
		o.leases[u.Source] = u.Count
	case u.Endpoints:
		o.mutex.Lock()
		defer o.mutex.Unlock()
		o.endpoints[u.Source] = u.Count
	default:
		o.metric.CountSweptWorkloads(u.Source, u.Swept)
		o.mutex.Lock()
		defer o.mutex.Unlock()
		o.workloads[u.Source] = u.Count
	}

	return nil
}
