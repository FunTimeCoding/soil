package instrument

import telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"

func (i *Instrument) Flush(v any) {
	if i.command != "" {
		outcome := telemetryConstant.Success

		if v != nil {
			outcome = telemetryConstant.Error
		}

		i.record(i.command, outcome)
	}

	i.recorder.Flush()
	i.recorder.Close()
	i.reporter.RecoverFlush(v)
}
