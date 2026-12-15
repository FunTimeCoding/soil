package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
)

func (o *Tester) recorder() *recorder.Recorder {
	o.t.Helper()

	if o.recording == nil {
		o.recording = recorder.New(
			o.Records(),
			prometheusConstant.HistoryRetention,
		)
	}

	return o.recording
}
