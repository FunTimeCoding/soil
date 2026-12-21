package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/task_projection"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/ansible_event_tester"
	"testing"
	"time"
)

func TestTaskProjectionStatusPerHostAndTask(t *testing.T) {
	var actual []string

	for _, r := range ansible_event_tester.New(t).Results() {
		actual = append(
			actual,
			fmt.Sprintf("%s %s %s", r.Task, r.Host, r.Status),
		)
	}

	assert.Strings(
		t,
		[]string{
			"Bravo command alfa ok",
			"Bravo command zulu unreachable",
			"Charlie change alfa changed",
			"Echo skipped alfa skipped",
			"Foxtrot loop alfa ok",
			"India hidden alfa ok",
			"Kilo failure alfa failed",
			"Lima rescue alfa ok",
			"Mike ignored alfa ignored",
			"Delta handler alfa ok",
			"Oscar failure alfa failed",
		},
		actual,
	)
}

func TestTaskProjectionNotifiedTaskMarked(t *testing.T) {
	var actual []string

	for _, r := range ansible_event_tester.New(t).Results() {
		if r.Notified {
			actual = append(actual, r.Task)
		}
	}

	assert.Strings(t, []string{"Delta handler"}, actual)
}

func TestTaskProjectionPlayCarriedToTask(t *testing.T) {
	var actual []string

	for _, r := range ansible_event_tester.New(t).Results() {
		actual = append(actual, r.Play)
	}

	assert.Strings(
		t,
		[]string{
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"Alfa play",
			"November play",
		},
		actual,
	)
}

func TestTaskProjectionHostTimeFromTaskStartToResult(t *testing.T) {
	r := ansible_event_tester.New(t).Results()[1]
	assert.String(t, "zulu", r.Host)
	assert.Any(
		t,
		time.Date(2026, 12, 1, 0, 40, 30, 430980000, time.UTC),
		r.Start,
	)
	assert.Any(t, time.Date(2026, 12, 1, 0, 40, 33, 468587000, time.UTC), r.End)
}

func TestRunnerEventWithoutTaskProjectsNothing(t *testing.T) {
	e, f := ansible_event.Parse(
		[]byte(
			`{"_event": "v2_runner_on_ok", "hosts": {"alfa": {"changed": false}}}`,
		),
	)
	assert.NoError(t, f)
	assert.Count(t, 0, task_projection.New().Add(e))
}

func TestMalformedAnsibleEventLineRefused(t *testing.T) {
	_, e := ansible_event.Parse([]byte(constant.ViewRecap))
	assert.Error(t, e)
}
