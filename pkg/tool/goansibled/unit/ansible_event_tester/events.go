package ansible_event_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func (o *Tester) Events() []*ansible_event.Event {
	o.t.Helper()
	var result []*ansible_event.Event

	for _, line := range split.NewLine(constant.FixtureRunEvents) {
		if line == "" {
			continue
		}

		e, f := ansible_event.Parse([]byte(line))
		assert.NoError(o.t, f)
		result = append(result, e)
	}

	return result
}
