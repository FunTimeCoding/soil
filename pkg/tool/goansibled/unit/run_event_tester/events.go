package run_event_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
)

func (o *Tester) Events() []*run_event.Event {
	o.t.Helper()
	var result []*run_event.Event

	for _, line := range split.NewLine(constant.FixtureRunEvents) {
		if line == "" {
			continue
		}

		e, f := run_event.Parse([]byte(line))
		assert.FatalOnError(o.t, f)
		result = append(result, e)
	}

	return result
}
