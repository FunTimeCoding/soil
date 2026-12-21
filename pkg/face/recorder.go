package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
)

type Recorder interface {
	Record(
		x context.Context,
		r *record.Record,
	)
}
