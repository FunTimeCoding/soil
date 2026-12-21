package mock_recorder

import (
	"context"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
)

func (r *Recorder) Record(
	_ context.Context,
	e *record.Record,
) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.calls = append(r.calls, e)
}
