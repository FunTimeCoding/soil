package instrument

import "github.com/funtimecoding/soil/pkg/telemetry"

func (i *Instrument) Flush(v any) {
	if i.command != "" {
		i.record(i.command, telemetry.Outcome(v))
	}

	i.recorder.Flush()
	i.recorder.Close()
	i.reporter.RecoverFlush(v)
}
