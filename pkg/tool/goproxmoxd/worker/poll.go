package worker

import "context"

func (w *Worker) Poll(x context.Context) {
	samples := w.refresh(x)

	if x.Err() != nil {
		return
	}

	for _, v := range samples {
		w.collector.Clear(v.Hypervisor)

		if v.Failure != nil {
			w.logFailure(v.Hypervisor, v.Failure)
			w.collector.SetScrape(v.Hypervisor, false, v.Duration)

			continue
		}

		w.gauge(v)
		w.collector.SetScrape(v.Hypervisor, true, v.Duration)
	}
}
