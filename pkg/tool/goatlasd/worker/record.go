package worker

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
)

func (w *Worker) record(o *outcome.Outcome) {
	w.metric.ObserveCollect(o.Source, o.Took)
	w.metric.CountFailure(o.Source, o.Error != nil)

	switch {
	case unavailable.Is(o.Error):
		w.logger.Plain(constant.SourceAwayFormat, o.Source, o.Error)
	case o.Error != nil:
		w.reporter.CaptureException(o.Error)
	case o.Leases:
		w.metric.SetLeases(o.Source, o.Count)
		w.metric.CountSweptLeases(o.Source, o.Swept)
	default:
		w.metric.SetWorkloads(o.Source, o.Count)
		w.metric.CountSweptWorkloads(o.Source, o.Swept)
	}
}
