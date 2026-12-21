package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/types/host_result"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/host_report"
	"testing"
)

func TestHostReportReadsAnsibleEvents(t *testing.T) {
	var events []*ansible_event.Event

	for _, line := range split.NewLine(constant.FixtureAdHocEvents) {
		if line == "" {
			continue
		}

		e, f := ansible_event.Parse([]byte(line))
		assert.NoError(t, f)
		events = append(events, e)
	}

	assert.Any(
		t,
		[]*host_result.Result{
			host_result.New("alfa", "error", 3, "hello", "oops"),
			host_result.New(
				"bravo",
				"unreachable",
				0,
				"",
				"Task failed: Failed to connect to the host via ssh: ssh: connect to host 192.0.2.1 port 22: Operation timed out",
			),
		},
		host_report.Results(events),
	)
}
